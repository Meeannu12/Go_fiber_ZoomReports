package config

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var MongoClient *mongo.Client

// normalizeMongoURI switches localhost to 127.0.0.1 so Linux does not stall on IPv6 [::1].
func normalizeMongoURI(uri string) string {
	uri = strings.TrimSpace(uri)
	if strings.HasPrefix(uri, "mongodb://localhost") {
		return strings.Replace(uri, "mongodb://localhost", "mongodb://127.0.0.1", 1)
	}
	return uri
}

func ConnectMongo() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	uri := normalizeMongoURI(os.Getenv("DB_URI"))
	if uri == "" {
		panic("DB_URI environment variable is empty")
	}

	opts := options.Client().
		ApplyURI(uri).
		SetMaxPoolSize(15).
		SetMinPoolSize(1).
		SetMaxConnIdleTime(2 * time.Minute).
		SetConnectTimeout(15 * time.Second).
		SetSocketTimeout(0). // Unlimited socket timeout so slow VPS queries never drop mid-stream
		SetServerSelectionTimeout(15 * time.Second)

	client, err := mongo.Connect(ctx, opts)
	if err != nil {
		panic(err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		panic(err)
	}

	MongoClient = client
	fmt.Println("✅ MongoDB connected successfully!")

	// Ensure only genuinely missing indexes exist (skipping any prefix already covered to save RAM/disk).
	go EnsureReportIndexes()
}

func GetCollection(dbName, collectionName string) *mongo.Collection {
	return MongoClient.Database(dbName).Collection(collectionName)
}

func hasIndexWithPrefix(ctx context.Context, coll *mongo.Collection, desired bson.D) bool {
	cursor, err := coll.Indexes().List(ctx)
	if err != nil {
		return false
	}
	defer cursor.Close(ctx)

	type indexDoc struct {
		Key bson.D `bson:"key"`
	}
	var indexes []indexDoc
	if err := cursor.All(ctx, &indexes); err != nil {
		return false
	}

	for _, idx := range indexes {
		if len(idx.Key) < len(desired) {
			continue
		}
		matches := true
		for i, elem := range desired {
			if idx.Key[i].Key != elem.Key {
				matches = false
				break
			}
		}
		if matches {
			return true
		}
	}
	return false
}

// EnsureReportIndexes creates missing non-unique report indexes idempotently without duplicating existing ones.
func EnsureReportIndexes() {
	if MongoClient == nil {
		return
	}

<<<<<<< HEAD
// 	// Select database name
// 	DB = client.Database("ZoomDB")
=======
	ctx := context.Background()
>>>>>>> 18fe215b016abdeae70cd0fc8a955a21a3b6bb4b

	type indexSpec struct {
		collection string
		keys       bson.D
	}

	specs := []indexSpec{
		{collection: "staffs", keys: bson.D{{Key: "role", Value: 1}, {Key: "employeeId", Value: 1}}},
		{collection: "calllogs", keys: bson.D{{Key: "employeeId", Value: 1}, {Key: "timestamp", Value: 1}}},
		{collection: "avyuktacalls", keys: bson.D{{Key: "employeeid", Value: 1}, {Key: "call_date", Value: 1}}},
		{collection: "avyuktacalls", keys: bson.D{{Key: "full_name", Value: 1}, {Key: "call_date", Value: 1}}},
		{collection: "avyuktacalls", keys: bson.D{{Key: "full_name", Value: 1}, {Key: "createdAt", Value: 1}}},
		{collection: "attendees", keys: bson.D{{Key: "Team", Value: 1}, {Key: "Date", Value: 1}}},
		{collection: "crmleads", keys: bson.D{{Key: "employeeid", Value: 1}, {Key: "lead", Value: 1}}},
		{collection: "dialerleads", keys: bson.D{{Key: "employeeid", Value: 1}}},
		{collection: "advisingleads", keys: bson.D{{Key: "employeeid", Value: 1}}},
		{collection: "clients", keys: bson.D{{Key: "employeeId", Value: 1}}},
		{collection: "salesleads", keys: bson.D{{Key: "Date of Enrollment", Value: 1}}},
		{collection: "officevisits", keys: bson.D{{Key: "Date", Value: 1}, {Key: "Fixed For", Value: 1}}},
		{collection: "reports", keys: bson.D{{Key: "reportName", Value: 1}}},
	}

	for _, spec := range specs {
		coll := GetCollection("ZoomDB", spec.collection)
		if hasIndexWithPrefix(ctx, coll, spec.keys) {
			continue
		}
		_, err := coll.Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys: spec.keys,
		})
		if err != nil {
			fmt.Printf("⚠️ Index ensure skipped for %s: %v\n", spec.collection, err)
		}
	}
}
