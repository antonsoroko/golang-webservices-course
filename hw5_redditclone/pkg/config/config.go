package config

import "time"

var TokenSecret = []byte("мой секретный ключ")
var TokenTTL = 7 * 24 * time.Hour
