package main

import (
	"fmt"
	"time"

	gocb "github.com/couchbase/gocb/v2"
)

func Example_subdoc() {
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
	collection := bucket.Scope("inventory").Collection("airline")

	// We wait until the bucket is definitely connected and setup.
	err = bucket.WaitUntilReady(5*time.Second, nil)
	if err != nil {
		panic(err)
	}

	// #tag::concurrent[]
	mops := []gocb.MutateInSpec{
		gocb.ArrayAppendSpec("public_likes", "Ann Smith", &gocb.ArrayAppendSpecOptions{}),
	}
	firstConcurrentResult, err := collection.MutateIn("hotel_1368", mops, &gocb.MutateInOptions{})
	if err != nil {
		panic(err)
	}

	mops = []gocb.MutateInSpec{
		gocb.ArrayAppendSpec("reviews", map[string]string{
			"author":  "Nedra Cronin",
			"content": "Very nice hotel",
		}, &gocb.ArrayAppendSpecOptions{}),
	}
	secondConcurrentResult, err := collection.MutateIn("hotel_1368", mops, &gocb.MutateInOptions{})
	if err != nil {
		panic(err)
	}
	// #end::concurrent[]
	fmt.Println(firstConcurrentResult.Cas())
	fmt.Println(secondConcurrentResult.Cas())

	_, err = collection.Upsert("player432", map[string]int{"gold": 1000}, &gocb.UpsertOptions{})
	if err != nil {
		panic(err)
	}

	// #tag::cas[]
	getRes, err := collection.Get("player432", &gocb.GetOptions{})
	if err != nil {
		panic(err)
	}

	mops = []gocb.MutateInSpec{
		gocb.DecrementSpec("gold", 150, &gocb.CounterSpecOptions{}),
	}
	decrementCasResult, err := collection.MutateIn("player432", mops, &gocb.MutateInOptions{
		Cas: getRes.Cas(),
	})
	if err != nil {
		panic(err)
	}
	// #end::cas[]
	fmt.Println(decrementCasResult)
}
