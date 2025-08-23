package main

import (
	context "context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"time"

	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	status "google.golang.org/grpc/status"
)

// тут вы пишете код
// обращаю ваше внимание - в этом задании запрещены глобальные переменные

func StartMyMicroservice(ctx context.Context, listenAddr string, aclData string) error {
	var acl map[string][]string
	err := json.Unmarshal([]byte(aclData), &acl)
	if err != nil {
		return err
	}

	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Println("can't listen port:", err)
		return err
	}

	adminServer := NewAdminServer()
	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			CheckACLUnary(acl),
			adminServer.sendLogsUnary(),
			adminServer.updateStatisticsUnary(),
		),
		grpc.ChainStreamInterceptor(
			CheckACLStreaming(acl),
			adminServer.sendLogsStreaming(),
			adminServer.updateStatisticsStreaming(),
		),
	)
	RegisterAdminServer(server, adminServer)
	RegisterBizServer(server, NewBizServer())

	go func(ctx context.Context) {
		<-ctx.Done()
		log.Println("stopping server at", listenAddr)
		server.GracefulStop()
	}(ctx)

	log.Println("starting server at", listenAddr)
	go func() {
		err := server.Serve(listener)
		if err != nil {
			log.Println("can't start server:", err)
		}
	}()
	return nil
}

func checkACL(acl map[string][]string, ctx context.Context, fullMethod string) error {
	md, _ := metadata.FromIncomingContext(ctx)
	consumer := md.Get("consumer")
	if len(consumer) == 0 || consumer[0] == "" {
		return status.Errorf(codes.Unauthenticated, "consumer metadata is required")
	}

	allowedMethods, ok := acl[consumer[0]]
	if !ok {
		return status.Errorf(codes.Unauthenticated, "consumer %s is not allowed", consumer[0])
	}
	methodAllowed := false
	for _, m := range allowedMethods {
		if strings.Contains(m, "*") {
			if match, _ := filepath.Match(m, fullMethod); match {
				methodAllowed = true
				break
			}
		}
		if m == fullMethod {
			methodAllowed = true
			break
		}
	}
	if !methodAllowed {
		return status.Errorf(codes.Unauthenticated, "consumer %s is not allowed to call %s", consumer[0], fullMethod)
	}
	return nil
}

func CheckACLStreaming(acl map[string][]string) grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if err := checkACL(acl, ss.Context(), info.FullMethod); err != nil {
			return err
		}
		return handler(srv, ss)
	}
}

func CheckACLUnary(acl map[string][]string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		if err := checkACL(acl, ctx, info.FullMethod); err != nil {
			return nil, err
		}

		return handler(ctx, req)
	}
}

type LoggingCallbackFunc func(*Event)

type statisticsType struct {
	methodName string
	consumer   string
}
type statisticsChannels struct {
	dataChan   chan *statisticsType
	cancelChan <-chan struct{}
	wg         sync.WaitGroup
}

type AdminSrv struct {
	// approach 1: streaming coroutine generates and register callback that we will run in sendLogs() and this callback sends back data to streaming coroutine
	loggingCallbacks      map[string]LoggingCallbackFunc
	loggingCallbacksMutex sync.RWMutex

	// approach 2: streaming coroutine create and register 2 channels (for data and for cancellation), then in sendLogs() we generate coroutine
	// that sends back data to streaming coroutine
	statisticsChannels      map[string]*statisticsChannels
	statisticsChannelsMutex sync.RWMutex

	UnimplementedAdminServer
}

func NewAdminServer() *AdminSrv {
	return &AdminSrv{
		loggingCallbacks:   make(map[string]LoggingCallbackFunc),
		statisticsChannels: make(map[string]*statisticsChannels),
	}
}

func GenerateCustomID(consumer string) string {
	currentTime := time.Now().UnixNano()
	randomNumber, _ := rand.Int(rand.Reader, big.NewInt(1000000))
	return fmt.Sprintf("%s-%d-%d", consumer, currentTime, randomNumber)
}

func (aSrv *AdminSrv) registerLoggingCallback(consumer string, callback LoggingCallbackFunc) string {
	id := GenerateCustomID(consumer)
	aSrv.loggingCallbacksMutex.Lock()
	aSrv.loggingCallbacks[id] = callback
	aSrv.loggingCallbacksMutex.Unlock()
	return id
}
func (aSrv *AdminSrv) deregisterLoggingCallback(id string) {
	aSrv.loggingCallbacksMutex.Lock()
	delete(aSrv.loggingCallbacks, id)
	aSrv.loggingCallbacksMutex.Unlock()
}

func (aSrv *AdminSrv) sendLogs(ctx context.Context, fullMethod string) {
	md, _ := metadata.FromIncomingContext(ctx)
	consumer := md.Get("consumer")[0]

	pr, _ := peer.FromContext(ctx)

	event := Event{
		Timestamp: time.Now().Unix(),
		Consumer:  consumer,
		Host:      pr.Addr.String(),
		Method:    fullMethod,
	}

	log.Printf("Created logging event: %v", &event)

	aSrv.loggingCallbacksMutex.RLock()
	for _, callback := range aSrv.loggingCallbacks {
		go callback(&event)
	}
	aSrv.loggingCallbacksMutex.RUnlock()
}

func (aSrv *AdminSrv) sendLogsUnary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		aSrv.sendLogs(ctx, info.FullMethod)
		return handler(ctx, req)
	}
}

func (aSrv *AdminSrv) sendLogsStreaming() grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		aSrv.sendLogs(ss.Context(), info.FullMethod)
		return handler(srv, ss)
	}
}

func (aSrv *AdminSrv) Logging(_ *Nothing, loggingServer Admin_LoggingServer) error {
	md, _ := metadata.FromIncomingContext(loggingServer.Context())
	consumer := md.Get("consumer")[0]

	logsChannel := make(chan *Event, 10)

	wg := sync.WaitGroup{}

	callbackID := aSrv.registerLoggingCallback(consumer, func(event *Event) {
		wg.Add(1)
		defer wg.Done()

		select {

		case logsChannel <- event:
			log.Println("Logging event sent to channel")

		// if we started to exit in main coroutine and thus we do not read from channel anymore and now channel is blocked
		// we also should exit here in order not to write to closed channel and in order to close this coroutine in general
		case <-loggingServer.Context().Done():
			log.Println("Exiting callback since client is disconnected")

		}
	})
	log.Println("Registered LoggingCallback")

	// Wait for cancel, deregister callback, waif for goroutines, close channel
	go func() {
		<-loggingServer.Context().Done()
		log.Println("Logging client is disconnected")
		aSrv.deregisterLoggingCallback(callbackID)
		wg.Wait()
		close(logsChannel)
	}()

	for event := range logsChannel {
		go func(event *Event) {
			err := loggingServer.Send(event)
			if err != nil {
				log.Println("Error sending event:", err)
			}
			log.Printf("Sent event to client %q: %v", consumer, event)
		}(event)
	}
	log.Println("Exiting 'process logs' coroutine since channel is closed")

	return nil
}

func (aSrv *AdminSrv) registerStatisticsChannels(consumer string, channels *statisticsChannels) string {
	id := GenerateCustomID(consumer)
	aSrv.statisticsChannelsMutex.Lock()
	aSrv.statisticsChannels[id] = channels
	aSrv.statisticsChannelsMutex.Unlock()
	return id
}
func (aSrv *AdminSrv) deregisterStatisticsChannels(id string) {
	aSrv.statisticsChannelsMutex.Lock()
	delete(aSrv.statisticsChannels, id)
	aSrv.statisticsChannelsMutex.Unlock()
}

func (aSrv *AdminSrv) updateStatistics(ctx context.Context, fullMethod string) {
	md, _ := metadata.FromIncomingContext(ctx)
	consumer := md.Get("consumer")[0]

	statistics := statisticsType{methodName: fullMethod, consumer: consumer}

	log.Printf("Created statistics %v", statistics)

	aSrv.statisticsChannelsMutex.RLock()
	for _, channels := range aSrv.statisticsChannels {
		channels.wg.Add(1)
		go func(channels *statisticsChannels) {
			defer channels.wg.Done()

			select {

			case channels.dataChan <- &statistics:
				log.Println("Statistics sent to channel")

			// if we started to exit in main coroutine and thus we do not read from channel anymore and now channel is blocked
			// we also should exit here in order not to write to closed channel and in order to close this coroutine in general
			case <-channels.cancelChan:
				log.Println("Exiting 'send statistics to channel' coroutine since client is disconnected")

			}
		}(channels)
	}
	aSrv.statisticsChannelsMutex.RUnlock()
}

func (aSrv *AdminSrv) updateStatisticsUnary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		aSrv.updateStatistics(ctx, info.FullMethod)
		return handler(ctx, req)
	}
}

func (aSrv *AdminSrv) updateStatisticsStreaming() grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		aSrv.updateStatistics(ss.Context(), info.FullMethod)
		return handler(srv, ss)
	}
}

func (aSrv *AdminSrv) Statistics(interval *StatInterval, statisticsServer Admin_StatisticsServer) error {
	md, _ := metadata.FromIncomingContext(statisticsServer.Context())
	consumer := md.Get("consumer")[0]

	channels := &statisticsChannels{
		dataChan:   make(chan *statisticsType, 10),
		cancelChan: statisticsServer.Context().Done(),
	}

	channelsID := aSrv.registerStatisticsChannels(consumer, channels)
	log.Println("Registered StatisticsChannels")

	timer := time.NewTicker(time.Duration(interval.IntervalSeconds) * time.Second)

	statisticsDataByMethod := make(map[string]uint64)
	statisticsDataByConsumer := make(map[string]uint64)

	// Wait for cancel, deregister channel, waif for goroutines, close channel
	go func() {
		<-statisticsServer.Context().Done()
		log.Println("Statistics client is disconnected")
		aSrv.deregisterStatisticsChannels(channelsID)
		channels.wg.Wait()
		close(channels.dataChan)
	}()

	mu := new(sync.Mutex)
	// Process statistics: read, update counters, send
	for {
		select {
		case event, ok := <-channels.dataChan:
			if !ok {
				log.Println("Exiting 'process statistics' coroutine since channel is closed")
				return nil
			}
			mu.Lock()
			statisticsDataByMethod[event.methodName]++
			statisticsDataByConsumer[event.consumer]++
			mu.Unlock()

		case <-timer.C:
			go func() {
				mu.Lock()
				statistics := &Stat{
					Timestamp:  time.Now().Unix(),
					ByMethod:   statisticsDataByMethod,
					ByConsumer: statisticsDataByConsumer,
				}
				// could use clear() in golang 1.21
				statisticsDataByMethod = make(map[string]uint64)
				statisticsDataByConsumer = make(map[string]uint64)
				mu.Unlock()

				err := statisticsServer.Send(statistics)
				if err != nil {
					log.Println("Error sending statistics:", err)
				}
				log.Printf("Sent statistics to client %q: %v", consumer, statistics)
			}()
		}
	}
}

type BizSrv struct {
	UnimplementedBizServer
}

func NewBizServer() *BizSrv {
	return &BizSrv{}
}
func (bSrv *BizSrv) Add(_ context.Context, nothing *Nothing) (*Nothing, error) {
	return nothing, nil
}
func (bSrv *BizSrv) Check(_ context.Context, nothing *Nothing) (*Nothing, error) {
	return nothing, nil
}
func (bSrv *BizSrv) Test(_ context.Context, nothing *Nothing) (*Nothing, error) {
	return nothing, nil
}
