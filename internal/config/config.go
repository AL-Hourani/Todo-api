package config

import "os"

type Config struct {
	MongoURI string
	Port     string
	DBName   string
}

func Load() Config {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017/"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbname := os.Getenv("DB_Name")
	if dbname == "" {
		dbname = "todo"
	}

	return Config{
		MongoURI: uri,
		Port: port,
		DBName: dbname,
	}
}