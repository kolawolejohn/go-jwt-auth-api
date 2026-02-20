package product

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Repo struct {
	col *mongo.Collection
}

var (
	ErrNotFound  = errors.New("product not found")
	ErrInvalidID = errors.New("invalid product id")
)

func NewRepo(db *mongo.Database) *Repo {
	return &Repo{col: db.Collection("products")}
}

func (r *Repo) Create(ctx context.Context, p Product) (Product, error) {
	optCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	p.CreatedAt = time.Now().UTC()
	p.UpdatedAt = p.CreatedAt
	p.Deleted = false
	p.DeletedAt = nil

	res, err := r.col.InsertOne(optCtx, p)
	if err != nil {
		return Product{}, fmt.Errorf("product insertion failed: %w", err)
	}

	id, ok := res.InsertedID.(primitive.ObjectID)
	if !ok {
		return Product{}, fmt.Errorf("product insertion failed: inserted id is not ObjectID")
	}

	p.ID = id

	return p, nil
}

func (r *Repo) FindByID(ctx context.Context, id string) (Product, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return Product{}, ErrInvalidID
	}

	filter := bson.M{"_id": objID, "deleted": false}
	var p Product

	optCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = r.col.FindOne(optCtx, filter).Decode(&p)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return Product{}, ErrNotFound
		}
		return Product{}, fmt.Errorf("find product by id failed: %w", err)
	}

	return p, nil
}

func (r *Repo) List(ctx context.Context, page int64, limit int64) ([]Product, int64, error) {
	optCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{"deleted": false}

	total, err := r.col.CountDocuments(optCtx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("count products failed: %w", err)
	}

	skip := (page - 1) * limit

	opts := options.Find().SetSkip(skip).SetLimit(limit)

	cur, err := r.col.Find(optCtx, filter, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("list products failed: %w", err)
	}
	defer cur.Close(optCtx)

	var products []Product

	for cur.Next(optCtx) {
		var p Product
		if err := cur.Decode(&p); err != nil {
			return nil, 0, fmt.Errorf("decode product failed: %w", err)
		}
		products = append(products, p)
	}

	if err := cur.Err(); err != nil {
		return nil, 0, fmt.Errorf("cursor error: %w", err)
	}

	return products, total, nil
}

func (r *Repo) Update(ctx context.Context, id string, input ProductUpdateInput) (Product, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return Product{}, ErrInvalidID
	}

	filter := bson.M{"_id": objID, "deleted": false}

	set := bson.M{}

	if input.Name != nil {
		set["name"] = *input.Name
	}
	if input.Description != nil {
		set["description"] = *input.Description
	}
	if input.PriceCents != nil {
		set["priceCents"] = *input.PriceCents
	}

	set["updatedAt"] = time.Now().UTC()

	update := bson.M{
		"$set": set,
	}

	optCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updated Product

	err = r.col.FindOneAndUpdate(optCtx, filter, update, opts).Decode(&updated)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return Product{}, ErrNotFound
		}
		return Product{}, fmt.Errorf("update product failed: %w", err)
	}

	return updated, nil
}

func (r *Repo) Delete(ctx context.Context, id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return ErrInvalidID
	}

	filter := bson.M{"_id": objID, "deleted": false}

	optCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"deleted":   true,
			"deletedAt": time.Now().UTC(),
			"updatedAt": time.Now().UTC(),
		},
	}

	res, err := r.col.UpdateOne(optCtx, filter, update)
	if err != nil {
		return fmt.Errorf("soft delete product failed: %w", err)
	}

	if res.MatchedCount == 0 {
		return ErrNotFound
	}

	return nil
}
