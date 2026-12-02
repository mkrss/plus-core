package registry

import "go.mongodb.org/mongo-driver/v2/mongo"

type MongoRegistry struct {
	registry[*mongo.Client]
}
