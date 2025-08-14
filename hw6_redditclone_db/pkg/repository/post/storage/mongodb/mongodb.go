package mongodb

import (
	"cmp"
	"context"
	"errors"
	"log"
	"redditclone/pkg/entity"
	"slices"

	"github.com/google/uuid"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type mongoStorage struct {
	collection *mongo.Collection
}

func NewMongoStorage(db *mongo.Database) (*mongoStorage, error) {
	if db == nil {
		return nil, errors.New("database connection is required for MongoDB storage")
	}
	collection := db.Collection("posts")
	return &mongoStorage{collection: collection}, nil
}

func (s *mongoStorage) Create(ctx context.Context, p *entity.Post) error {
	p.ID = uuid.NewString()
	result, err := s.collection.InsertOne(ctx, p)
	if err != nil {
		log.Printf("Error inserting post %s: %v", p.ID, err)
		return err
	}
	log.Printf("MongoDB InsertOne Post result: %#v", result)
	return nil
}

func (s *mongoStorage) Update(ctx context.Context, p entity.Post) error {
	result, err := s.collection.UpdateOne(ctx, bson.M{"_id": p.ID}, bson.M{"$set": p})
	if err != nil {
		log.Printf("Error updating post %s: %v", p.ID, err)
		return err
	}
	log.Printf("MongoDB UpdateOne Post result: %#v", result)
	return nil
}

func (s *mongoStorage) UpdateViews(ctx context.Context, id string, views int) error {
	p, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}
	p.Views = views
	log.Printf("Updating post %s views to %d", id, views)
	return s.Update(ctx, p)
}

func (s *mongoStorage) Remove(ctx context.Context, id string) error {
	result, err := s.collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		log.Printf("Error deleting post %s: %v", id, err)
		return err
	}
	log.Printf("MongoDB DeleteOne Post result: %#v", result)
	return nil
}

func (s *mongoStorage) GetByID(ctx context.Context, id string) (entity.Post, error) {
	filter := bson.M{"_id": id}
	var post entity.Post
	err := s.collection.FindOne(ctx, filter).Decode(&post)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			err = entity.ErrPostNotFound
		}
		log.Printf("Error getting post %s: %v", id, err)
		return entity.Post{}, err
	}
	return post, nil
}

func (s *mongoStorage) GetByAuthorID(ctx context.Context, authorID string) ([]entity.Post, error) {
	filter := bson.M{"author_id": authorID}
	cursor, err := s.collection.Find(ctx, filter)
	if err != nil {
		log.Printf("Error querying posts by author %s: %v", authorID, err)
		return nil, err
	}
	defer cursor.Close(ctx)

	var posts []entity.Post
	if err = cursor.All(ctx, &posts); err != nil {
		log.Printf("Error decoding posts by author %s: %v", authorID, err)
		return nil, err
	}

	slices.SortFunc(posts, func(a, b entity.Post) int {
		return cmp.Compare(b.Created.Unix(), a.Created.Unix())
	})
	return posts, nil
}

func (s *mongoStorage) GetByCategory(ctx context.Context, category string) ([]entity.Post, error) {
	filter := bson.M{"category": category}
	cursor, err := s.collection.Find(ctx, filter)
	if err != nil {
		log.Printf("Error querying posts by category %s: %v", category, err)
		return nil, err
	}
	defer cursor.Close(ctx)

	var posts []entity.Post
	if err = cursor.All(ctx, &posts); err != nil {
		log.Printf("Error decoding posts by category %s: %v", category, err)
		return nil, err
	}

	slices.SortFunc(posts, func(a, b entity.Post) int {
		return cmp.Compare(b.Score, a.Score)
	})
	return posts, nil
}

func (s *mongoStorage) GetAll(ctx context.Context) ([]entity.Post, error) {
	filter := bson.M{}
	cursor, err := s.collection.Find(ctx, filter)
	if err != nil {
		log.Printf("Error querying all posts: %v", err)
		return nil, err
	}
	defer cursor.Close(ctx)

	var posts []entity.Post
	if err = cursor.All(ctx, &posts); err != nil {
		log.Printf("Error decoding all posts: %v", err)
		return nil, err
	}

	slices.SortFunc(posts, func(a, b entity.Post) int {
		return cmp.Compare(b.Score, a.Score)
	})
	return posts, nil
}

func (s *mongoStorage) Close() error {
	return s.collection.Database().Client().Disconnect(context.TODO())
}
