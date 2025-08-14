package mongodb

import (
	"context"
	"errors"
	"log"
	"redditclone/pkg/entity"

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

func (s *mongoStorage) Add(ctx context.Context, post *entity.Post, c *entity.Comment) error {
	c.ID = uuid.NewString()

	post.Comments = append(post.Comments, *c)

	result, err := s.collection.UpdateOne(ctx, bson.M{"_id": post.ID}, bson.M{"$push": bson.M{"comments": c}})
	if err != nil {
		log.Printf("Error updating post %s: %v", post.ID, err)
		return err
	}
	log.Printf("MongoDB UpdateOne Comment result: %#v", result)
	return err
}

// in MongoDB we store comments and votes inside the Post document
func (s *mongoStorage) GetAll(ctx context.Context, post *entity.Post) ([]entity.Comment, error) {
	return post.Comments, nil
}

func (s *mongoStorage) GetByID(ctx context.Context, post *entity.Post, commentID string) (entity.Comment, error) {
	for _, comment := range post.Comments {
		if comment.ID == commentID {
			return comment, nil
		}
	}
	return entity.Comment{}, entity.ErrCommentNotFound
}

func (s *mongoStorage) Remove(ctx context.Context, post *entity.Post, commentID string) error {
	for i, comment := range post.Comments {
		if comment.ID == commentID {
			post.Comments = append(post.Comments[:i], post.Comments[i+1:]...)
			result, err := s.collection.UpdateOne(ctx,
				bson.M{"_id": post.ID},
				bson.M{"$pull": bson.M{"comments": bson.M{"_id": commentID}}},
			)
			if err != nil {
				log.Printf("Error updating post %s: %v", post.ID, err)
				return err
			}
			log.Printf("MongoDB UpdateOne Comment result: %#v", result)
			return nil
		}
	}
	return entity.ErrCommentNotFound
}

func (s *mongoStorage) RemoveAll(ctx context.Context, post *entity.Post) error {
	result, err := s.collection.UpdateOne(ctx, bson.M{"_id": post.ID}, bson.M{"$unset": bson.M{"comments": ""}})
	if err != nil {
		log.Printf("Error updating post %s: %v", post.ID, err)
		return err
	}
	log.Printf("MongoDB UpdateOne Comment result: %#v", result)
	return nil
}

func (s *mongoStorage) Close() error {
	return s.collection.Database().Client().Disconnect(context.TODO())
}
