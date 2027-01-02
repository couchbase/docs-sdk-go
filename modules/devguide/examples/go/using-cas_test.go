package main

import (
	"errors"
	"time"

	"github.com/couchbase/gocb/v2"
)

func Example_usingCas() {
	opts := gocb.ClusterOptions{
		Authenticator: gocb.PasswordAuthenticator{
			Username: "Administrator",
			Password: "password",
		},
	}
	cluster, err := gocb.Connect("localhost", opts)
	if err != nil {
		panic(err)
	}

	bucket := cluster.Bucket("travel-sample")
	collection := bucket.Scope("inventory").Collection("airport")

	// We wait until the bucket is definitely connected and setup.
	err = bucket.WaitUntilReady(5*time.Second, nil)
	if err != nil {
		panic(err)
	}

	_, err = collection.Upsert("userID", user{VisitCount: 0}, nil)
	if err != nil {
		panic(err)
	}

	replaceWithCas(collection, "userID")
	lockingAndCas(collection)

	cluster.Close(nil)
}

// #tag::handlingerrors[]
type user struct {
	VisitCount int `json:"visitCount"`
}

func replaceWithCas(collection *gocb.Collection, userID string) {
	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		// Get the current document contents
		getRes, err := collection.Get(userID, nil)
		if err != nil {
			panic(err)
		}

		// Increment the visit count
		var userDoc user
		err = getRes.Content(&userDoc)
		if err != nil {
			panic(err)
		}
		userDoc.VisitCount++

		// Attempt to replace the document using CAS
		_, err = collection.Replace(userID, userDoc, &gocb.ReplaceOptions{
			Cas: getRes.Cas(),
		})
		if err != nil {
			// Check if the error thrown is a cas mismatch, if it is, we retry
			if errors.Is(err, gocb.ErrCasMismatch) {
				continue
			}
			panic(err)
		}

		// If no errors occured during the replace, we can exit our retry loop
		break
	}
}

// #end::handlingerrors[]

func lockingAndCas(collection *gocb.Collection) {
	// #tag::locking[]
	getRes, err := collection.GetAndLock("airport_1263", 2*time.Second, nil)
	if err != nil {
		panic(err)
	}

	lockedCas := getRes.Cas()

	/* an example of simply unlocking the document:
	collection.Unlock("key", lockedCas, nil)
	*/

	_, err = collection.Replace("airport_1263", "new value", &gocb.ReplaceOptions{
		Cas: lockedCas,
	})
	// #end::locking[]
	if err != nil {
		panic(err)
	}
}
