package database

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Mongo *Database

type Database struct {
	Client *mongo.Client
}

func NewDatabase() (*Database, error) {
	c, err := mongo.Connect(context.Background(), options.Client().ApplyURI("mongodb://localhost:27017"), options.Client().SetServerSelectionTimeout(5*time.Second))
	if err != nil {
		return nil, err
	}

	if err = c.Ping(context.Background(), nil); err != nil {
		return nil, err
	}

	return &Database{Client: c}, nil
}

func Init() error {
	db, err := NewDatabase()
	if err != nil {
		return err
	}

	Mongo = db
	return nil
}

func (db *Database) Close() {
	db.Client.Disconnect(context.Background())
}

func (db *Database) HealthCheck() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return db.Client.Ping(ctx, nil)
}

func (db *Database) GetMaps() ([]GameMap, error) {
	collection := db.Client.Database("paserver").Collection("maps")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cursor, err := collection.Find(ctx, bson.D{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var maps []GameMap
	if err = cursor.All(ctx, &maps); err != nil {
		return nil, err
	}
	return maps, nil
}

func (db *Database) GetMapByFilename(filename string) (*GameMap, error) {
	collection := db.Client.Database("paserver").Collection("maps")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var gameMap GameMap
	err := collection.FindOne(ctx, bson.D{{Key: "MAP_FILENAME", Value: filename}}).Decode(&gameMap)
	if err != nil {
		return nil, err
	}
	return &gameMap, nil
}
