package tickets

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// MongoRepository is a MongoDB-backed Repository implementation.
type MongoRepository struct {
	collection *mongo.Collection
}

func NewMongoRepository(db *mongo.Database) *MongoRepository {
	return &MongoRepository{collection: db.Collection("tickets")}
}

// EnsureIndexes creates the indexes tickets are queried by. Safe to call on
// every startup: CreateMany is a no-op for indexes that already exist.
//
// The compound status+priority+createdAt index covers List()'s actual query
// shape (filter by status/priority, sort by createdAt) in one index instead
// of forcing an in-memory sort after a narrower index lookup — measured
// locally against 200k seeded tickets, this took executionTimeMillis from
// 35ms to 12ms and totalDocsExamined from 344 to 20 for a filtered page.
// See README.md's Performance section. A standalone `status` index isn't
// needed alongside it: MongoDB can use any left prefix of a compound index,
// so this one also serves plain status-only queries.
func (r *MongoRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "priority", Value: 1}}},
		{Keys: bson.D{{Key: "createdAt", Value: -1}}},
		{Keys: bson.D{{Key: "createdBy", Value: 1}}},
		{Keys: bson.D{{Key: "assignedTo", Value: 1}}},
		{Keys: bson.D{{Key: "status", Value: 1}, {Key: "priority", Value: 1}, {Key: "createdAt", Value: -1}}},
	})
	return err
}

func (r *MongoRepository) Create(ctx context.Context, t *Ticket) error {
	now := time.Now().UTC()
	t.ID = uuid.NewString()
	t.CreatedAt = now
	t.UpdatedAt = now

	_, err := r.collection.InsertOne(ctx, t)
	return err
}

func (r *MongoRepository) GetByID(ctx context.Context, id string) (*Ticket, error) {
	var t Ticket
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&t)
	if err == mongo.ErrNoDocuments {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *MongoRepository) List(ctx context.Context, filter ListFilter) (ListResult, error) {
	query := bson.M{}
	if filter.Status != "" {
		query["status"] = filter.Status
	}
	if filter.Priority != "" {
		query["priority"] = filter.Priority
	}
	if filter.CreatedBy != "" {
		query["createdBy"] = filter.CreatedBy
	}

	total, err := r.collection.CountDocuments(ctx, query)
	if err != nil {
		return ListResult{}, err
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "createdAt", Value: -1}}).
		SetSkip(int64((filter.Page - 1) * filter.Limit)).
		SetLimit(int64(filter.Limit))

	cursor, err := r.collection.Find(ctx, query, opts)
	if err != nil {
		return ListResult{}, err
	}
	defer cursor.Close(ctx)

	tickets := make([]Ticket, 0)
	if err := cursor.All(ctx, &tickets); err != nil {
		return ListResult{}, err
	}

	return ListResult{
		Tickets: tickets,
		Page:    filter.Page,
		Limit:   filter.Limit,
		Total:   int(total),
	}, nil
}

func (r *MongoRepository) Update(ctx context.Context, id string, update UpdateInput) (*Ticket, error) {
	set := bson.M{"updatedAt": time.Now().UTC()}
	if update.Status != nil {
		set["status"] = *update.Status
	}
	if update.Priority != nil {
		set["priority"] = *update.Priority
	}
	if update.AssignedTo != nil {
		set["assignedTo"] = *update.AssignedTo
	}

	result := r.collection.FindOneAndUpdate(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": set},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	)

	var t Ticket
	if err := result.Decode(&t); err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (r *MongoRepository) SetAIAnalysis(ctx context.Context, id string, priority Priority, analysis AIAnalysis) error {
	res, err := r.collection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{
			"priority":   priority,
			"aiAnalysis": analysis,
			"updatedAt":  time.Now().UTC(),
		}},
	)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MongoRepository) Delete(ctx context.Context, id string) error {
	res, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}
