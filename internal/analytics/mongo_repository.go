package analytics

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type MongoRepository struct {
	collection *mongo.Collection
}

func NewMongoRepository(db *mongo.Database) *MongoRepository {
	return &MongoRepository{collection: db.Collection("tickets")}
}

func (r *MongoRepository) Summary(ctx context.Context) (Summary, error) {
	total, err := r.collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		return Summary{}, err
	}

	byStatus, err := r.countBy(ctx, "$status")
	if err != nil {
		return Summary{}, err
	}
	byPriority, err := r.countBy(ctx, "$priority")
	if err != nil {
		return Summary{}, err
	}
	byCategory, err := r.countBy(ctx, "$aiAnalysis.category")
	if err != nil {
		return Summary{}, err
	}

	return Summary{
		Total:      int(total),
		ByStatus:   byStatus,
		ByPriority: byPriority,
		ByCategory: byCategory,
	}, nil
}

// countBy runs a $group aggregation on the given field expression (e.g.
// "$status") and returns a map of value -> document count.
func (r *MongoRepository) countBy(ctx context.Context, field string) (map[string]int, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: field},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	result := make(map[string]int)
	for cursor.Next(ctx) {
		var doc struct {
			ID    string `bson:"_id"`
			Count int    `bson:"count"`
		}
		if err := cursor.Decode(&doc); err != nil {
			return nil, err
		}
		key := doc.ID
		if key == "" {
			key = "unclassified"
		}
		result[key] = doc.Count
	}
	return result, cursor.Err()
}
