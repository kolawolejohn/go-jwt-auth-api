package user

import (
	"context"
	"errors"
	"fmt"
	"strings"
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
	ErrNotFound  = errors.New("user not found")
	ErrInvalidID = errors.New("invalid user id")
)

func NewRepo(db *mongo.Database) *Repo {
	return &Repo{col: db.Collection("users")}
}

func (r *Repo) FindByEmail(ctx context.Context, email string) (User, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	filter := bson.M{"email": email, "deleted": false}
	var user User

	optCtx, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	err := r.col.FindOne(optCtx, filter).Decode(&user)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return User{}, fmt.Errorf("user not found: %w", err)
		}
		return User{}, fmt.Errorf("find by email failed %w", err)
	}

	return user, nil
}

func (r *Repo) FindByID(ctx context.Context, id string) (User, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return User{}, ErrInvalidID
	}

	filter := bson.M{"_id": objID, "deleted": false}
	var user User

	optCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = r.col.FindOne(optCtx, filter).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return User{}, ErrNotFound
		}
		return User{}, fmt.Errorf("find by id failed %w", err)
	}

	return user, nil
}

func (r *Repo) Create(ctx context.Context, user User) (User, error) {
	optCtx, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	user.Deleted = false
	user.DeletedAt = nil

	res, err := r.col.InsertOne(optCtx, user)

	if err != nil {
		return User{}, fmt.Errorf("user insertion failed: %w", err)
	}

	id, ok := res.InsertedID.(primitive.ObjectID)

	if !ok {
		return User{}, fmt.Errorf("user insertion failed: inserted id is not ObjectID")
	}

	user.ID = id

	return user, nil
}

func (r *Repo) List(ctx context.Context, page int64, limit int64) ([]User, int64, error) {
	optCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{"deleted": false}

	total, err := r.col.CountDocuments(optCtx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("count users failed: %w", err)
	}

	skip := (page - 1) * limit

	opts := options.Find().SetSkip(skip).SetLimit(limit)

	cur, err := r.col.Find(optCtx, filter, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("list users failed: %w", err)
	}
	defer cur.Close(optCtx)

	var users []User

	for cur.Next(optCtx) {
		var u User
		if err := cur.Decode(&u); err != nil {
			return nil, 0, fmt.Errorf("decode user failed: %w", err)
		}
		users = append(users, u)
	}

	if err := cur.Err(); err != nil {
		return nil, 0, fmt.Errorf("cursor error: %w", err)
	}

	return users, total, nil
}

func (r *Repo) Update(ctx context.Context, id string, input UserUpdateInput) (User, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return User{}, ErrInvalidID
	}

	filter := bson.M{"_id": objID, "deleted": false}

	set := bson.M{}

	if input.Name != nil {
		set["name"] = *input.Name
	}
	if input.Role != nil {
		set["role"] = *input.Role
	}

	set["updatedAt"] = time.Now().UTC()

	update := bson.M{
		"$set": set,
	}

	optCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updated User

	err = r.col.FindOneAndUpdate(optCtx, filter, update, opts).Decode(&updated)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return User{}, ErrNotFound
		}
		return User{}, fmt.Errorf("update user failed: %w", err)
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

	now := time.Now().UTC()

	update := bson.M{
		"$set": bson.M{
			"deleted":   true,
			"deletedAt": now,
			"updatedAt": now,
		},
	}

	res, err := r.col.UpdateOne(optCtx, filter, update)
	if err != nil {
		return fmt.Errorf("soft delete user failed: %w", err)
	}

	if res.MatchedCount == 0 {
		return ErrNotFound
	}

	return nil
}
