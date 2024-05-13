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

type GameMap struct {
	CLOSE_ON_EMPTY_FLAG  bool   `bson:"CLOSE_ON_EMPTY_FLAG"`
	DESC_MSG_ID          int    `bson:"DESC_MSG_ID"`
	FRIENDLY_NAME_MSG_ID int    `bson:"FRIENDLY_NAME_MSG_ID"`
	GAME_CLASS_NAME      string `bson:"GAME_CLASS_NAME"`
	MAP_FILENAME         string `bson:"MAP_FILENAME"`
	MAP_GAME_ID          int    `bson:"MAP_GAME_ID"`
	MAP_TYPE             int    `bson:"MAP_TYPE"`
	MAX_PLAYERS_PER_TEAM int    `bson:"MAX_PLAYERS_PER_TEAM"`
	NAME_MSG_ID          int    `bson:"NAME_MSG_ID"`
	NON_COMBAT           int    `bson:"NON_COMBAT"`
	PARAMETERS           string `bson:"PARAMETERS"`
	PLAYER_CAP_HARD      int    `bson:"PLAYER_CAP_HARD"`
	PLAYER_CAP_SOFT      int    `bson:"PLAYER_CAP_SOFT"`
	SEASON_VALUE_ID      int    `bson:"SEASON_VALUE_ID"`
	TEAM_COUNT_MAX       int    `bson:"TEAM_COUNT_MAX"`
	TEAM_COUNT_MIN       int    `bson:"TEAM_COUNT_MIN"`
	TEAM_REQUIRED_FLAG   string `bson:"TEAM_REQUIRED_FLAG"`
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
