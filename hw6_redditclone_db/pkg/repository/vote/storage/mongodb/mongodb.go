package mongodb

import (
	"context"
	"errors"
	"log"
	"redditclone/pkg/entity"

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

func (s *mongoStorage) Add(ctx context.Context, post *entity.Post, v entity.Vote) error {
	post.Votes = append(post.Votes, v)

	result, err := s.collection.UpdateOne(ctx, bson.M{"_id": post.ID}, bson.M{"$push": bson.M{"votes": v}})
	if err != nil {
		log.Printf("Error updating post %s: %v", post.ID, err)
		return err
	}
	log.Printf("MongoDB UpdateOne Vote result: %#v", result)
	return err
}

// in MongoDB we store comments and votes inside the Post document
func (s *mongoStorage) GetAll(ctx context.Context, post *entity.Post) ([]entity.Vote, error) {
	return post.Votes, nil
}

func (s *mongoStorage) GetByAuthorID(ctx context.Context, post *entity.Post, authorID string) (entity.Vote, error) {
	for _, vote := range post.Votes {
		if vote.AuthorID == authorID {
			return vote, nil
		}
	}
	return entity.Vote{}, entity.ErrVoteNotFound
}

func (s *mongoStorage) UpdateByAuthorID(ctx context.Context, post *entity.Post, authorID string, newVote entity.VoteValue) error {
	for i, vote := range post.Votes {
		if vote.AuthorID == authorID {
			post.Votes[i].Vote = newVote

			// to update a specific vote by author_id
			filter := bson.M{
				"$and": bson.A{
					bson.M{"_id": post.ID},
					bson.M{"votes.author_id": authorID},
					//bson.M{"votes": vote}, // alternative to match the entire vote object
				},
			}
			// alternative: use elemMatch
			/*filter := bson.M{
				"$and": bson.A{
					bson.M{"_id": post.ID},
					bson.M{"votes": bson.M{"$elemMatch": bson.M{"author_id": authorID}}},
				},
			}*/
			update := bson.M{"$set": bson.M{"votes.$.vote": newVote}}
			result, err := s.collection.UpdateOne(ctx, filter, update)

			// to update all votes with the same author_id
			/*filter := bson.M{"_id": post.ID}
			update := bson.M{"$set": bson.M{"votes.$[v].vote": newVote}}
			identifier := []interface{}{
				bson.M{"v.author_id": authorID},
			}
			opts := options.UpdateOne().SetArrayFilters(identifier)
			result, err := s.collection.UpdateOne(ctx, filter, update, opts)*/

			if err != nil {
				log.Printf("Error updating post %s: %v", post.ID, err)
				return err
			}
			log.Printf("MongoDB UpdateOne Vote result: %#v", result)
			return nil
		}
	}
	return entity.ErrVoteNotFound
}

func (s *mongoStorage) RemoveByAuthorID(ctx context.Context, post *entity.Post, authorID string) error {
	for i, vote := range post.Votes {
		if vote.AuthorID == authorID {
			post.Votes = append(post.Votes[:i], post.Votes[i+1:]...)
			result, err := s.collection.UpdateOne(ctx,
				bson.M{"_id": post.ID},
				bson.M{"$pull": bson.M{"votes": bson.M{"author_id": authorID}}},
			)
			if err != nil {
				log.Printf("Error updating post %s: %v", post.ID, err)
				return err
			}
			log.Printf("RemoveByAuthorID: MongoDB UpdateOne Vote result: %#v", result)
			return nil
		}
	}
	return entity.ErrVoteNotFound
}

func (s *mongoStorage) RemoveAll(ctx context.Context, post *entity.Post) error {
	result, err := s.collection.UpdateOne(ctx, bson.M{"_id": post.ID}, bson.M{"$unset": bson.M{"votes": ""}})
	if err != nil {
		log.Printf("Error updating post %s: %v", post.ID, err)
		return err
	}
	log.Printf("MongoDB UpdateOne Vote result: %#v", result)
	return nil
}

func (s *mongoStorage) Close() error {
	return s.collection.Database().Client().Disconnect(context.TODO())
}
