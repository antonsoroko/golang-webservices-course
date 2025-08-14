package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"redditclone/pkg/entity"
	"redditclone/pkg/handlers"
	"redditclone/pkg/middleware"
	"redditclone/pkg/repository/comment"
	"redditclone/pkg/repository/post"
	"redditclone/pkg/repository/session"
	"redditclone/pkg/repository/user"
	"redditclone/pkg/repository/vote"

	"github.com/gorilla/mux"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	_ "github.com/jackc/pgx/v5/stdlib" // PostgreSQL driver
)

func main() {
	router := mux.NewRouter()
	router.Use(middleware.AccessLog)

	// Initialize PostgreSQL database connection
	dsn := "postgres://redditclone:password@localhost:5432/redditclone"
	dbPostgreSQL, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("Unable to connect to PostgreSQL database: %v\n", err)
	}
	defer func() {
		if err := dbPostgreSQL.Close(); err != nil {
			log.Printf("Error disconnecting from PostgreSQL database: %v\n", err)
		}
	}()

	err = dbPostgreSQL.Ping() // вот тут будет первое подключение к базе
	if err != nil {
		log.Fatalf("PostgreSQL ping failed: %v\n", err)
	}
	var greeting string
	err = dbPostgreSQL.QueryRow("select 'Hello, world!'").Scan(&greeting)
	if err != nil {
		log.Fatalf("PostgreSQL QueryRow failed: %v\n", err)
	}
	log.Printf("PostgreSQL says: %s\n", greeting)

	// Initialize MongoDB client
	uri := "mongodb://root:password@localhost:27017/"
	mongoClient, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatalf("Unable to connect to MongoDB database: %v\n", err)
	}
	defer func() {
		if err := mongoClient.Disconnect(context.TODO()); err != nil {
			log.Printf("Error disconnecting from MongoDB database: %v\n", err)
		}
	}()
	// Send a ping to confirm a successful connection
	var result bson.M
	if err := mongoClient.Database("admin").RunCommand(context.TODO(), bson.M{"ping": 1}).Decode(&result); err != nil {
		log.Fatalf("MongoDB ping failed: %v\n", err)
	}
	log.Printf("MongoDB says: %#v\n", result)
	dbMongoDB := mongoClient.Database("redditclone")

	// Initialize Redis client
	redisClient := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // No password set
		DB:       0,  // Use default DB
	})
	status, err := redisClient.Ping(context.TODO()).Result()
	if err != nil {
		log.Fatalf("Unable to connect to Redis: %v\n", err)
	}
	log.Printf("Redis says: %s\n", status)

	// User routes
	userStorage, err := user.NewUserStorage(&user.Config{StorageType: user.StorageTypeSQL, DB: dbPostgreSQL})
	if err != nil {
		log.Fatalf("Error initializing user storage: %v\n", err)
	}
	sessionStorage, err := session.NewSessionStorage(&session.Config{StorageType: session.StorageTypeRedis, RedisClient: redisClient})
	if err != nil {
		log.Fatalf("Error initializing session storage: %v\n", err)
	}
	userHandler := handlers.UserHandler{UserRepo: userStorage, SessionRepo: sessionStorage}
	userRoutes := router.Headers("Content-Type", "application/json")
	userSubRouter := userRoutes.Subrouter()
	userSubRouter.HandleFunc("/api/register", userHandler.Register).Methods("POST") // №1
	userSubRouter.HandleFunc("/api/login", userHandler.Login).Methods("POST")       // №2

	// Posts routes
	postStorage, err := post.NewPostStorage(&post.Config{StorageType: post.StorageTypeMongoDB, MongoDB: dbMongoDB})
	if err != nil {
		log.Fatalf("Error initializing post storage: %v\n", err)
	}
	voteStorage, err := vote.NewVoteStorage(&vote.Config{StorageType: vote.StorageTypeMongoDB, MongoDB: dbMongoDB})
	if err != nil {
		log.Fatalf("Error initializing vote storage: %v\n", err)
	}
	commentStorage, err := comment.NewCommentStorage(&comment.Config{StorageType: comment.StorageTypeMongoDB, MongoDB: dbMongoDB})
	if err != nil {
		log.Fatalf("Error initializing comment storage: %v\n", err)
	}
	postHandler := handlers.PostHandler{PostRepo: postStorage, UserRepo: userStorage, VoteRepo: voteStorage, CommentRepo: commentStorage}
	// unauthorized routes
	router.HandleFunc("/api/posts/", postHandler.List).Methods("GET")               // №3
	router.HandleFunc("/api/posts/{category}", postHandler.Category).Methods("GET") // №5
	router.HandleFunc("/api/post/{post_id}", postHandler.Get).Methods("GET")        // №6
	router.HandleFunc("/api/user/{username}", postHandler.User).Methods("GET")      // №13
	// authorized routes
	// json routes
	postAuthJsonRoutes := router.Headers("Content-Type", "application/json")
	postAuthJsonSubRouter := postAuthJsonRoutes.Subrouter()
	postAuthJsonSubRouter.Use(middleware.NewAuthenticationChecker(sessionStorage))
	postAuthJsonSubRouter.HandleFunc("/api/posts", postHandler.Create).Methods("POST")                                // №4
	postAuthJsonSubRouter.HandleFunc("/api/post/{post_id}", postHandler.Remove).Methods("DELETE")                     // №12
	postAuthJsonSubRouter.HandleFunc("/api/post/{post_id}", postHandler.AddComment).Methods("POST")                   // №7
	postAuthJsonSubRouter.HandleFunc("/api/post/{post_id}/{comment_id}", postHandler.RemoveComment).Methods("DELETE") // №8
	// plain text routes
	postAuthSubRouter := router.NewRoute().Subrouter()
	postAuthSubRouter.Use(middleware.NewAuthenticationChecker(sessionStorage))
	postAuthSubRouter.HandleFunc("/api/post/{post_id}/upvote", postHandler.Vote(entity.Upvote)).Methods("GET")     // №9
	postAuthSubRouter.HandleFunc("/api/post/{post_id}/downvote", postHandler.Vote(entity.Downvote)).Methods("GET") // №10
	postAuthSubRouter.HandleFunc("/api/post/{post_id}/unvote", postHandler.Vote(entity.Unvote)).Methods("GET")     // №11

	// Static files routes
	// single page application routes
	indexHandler := func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./web/static/index.html")
	}
	router.HandleFunc("/", indexHandler).Methods("GET")
	router.NotFoundHandler = http.HandlerFunc(indexHandler)
	// static files
	staticHandler := http.FileServer(http.Dir("./web/static"))
	router.PathPrefix("/static").Handler(http.StripPrefix("/", staticHandler))
	router.PathPrefix("/favicon.ico").Handler(http.StripPrefix("/", staticHandler))

	log.Println("Starting HTTP server at :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatalf("Error starting HTTP server: %v\n", err)
	}
}
