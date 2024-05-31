package database

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Database struct {
	client *mongo.Client
}

func New() *Database {
	db := new(Database)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		panic(err)
	}
	db.client = client
	return db
}

func (db *Database) GetMaps() ([]GameMap, error) {
	collection := db.client.Database("paserver").Collection("maps")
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
	collection := db.client.Database("paserver").Collection("maps")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var gameMap GameMap
	err := collection.FindOne(ctx, bson.D{{Key: "MAP_FILENAME", Value: filename}}).Decode(&gameMap)
	if err != nil {
		return nil, err
	}
	return &gameMap, nil
}
