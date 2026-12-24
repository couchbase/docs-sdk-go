package main

import (
	"fmt"

	"github.com/couchbase/gocb/v2"
)

func Example_xattr() {
	// Connect to Cluster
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

	// tag::xattr[]
	_, err = collection.LookupIn("airport_1254", []gocb.LookupInSpec{
		gocb.GetSpec("$document.exptime", &gocb.GetSpecOptions{IsXattr: true}),
	}, nil)
	if err != nil {
		panic(err)
	}
	// end::xattr[]
}

func Example_applicationXattr() {
	// Connect to Cluster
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
	collection := bucket.Scope("inventory").Collection("hotel")

	// tag::xattr-write[]
	_, err = collection.MutateIn("hotel_1368", []gocb.MutateInSpec{
		gocb.UpsertSpec("audit.reviewed_by", "jsmith", &gocb.UpsertSpecOptions{
			IsXattr:    true,
			CreatePath: true,
		}),
	}, nil)
	if err != nil {
		panic(err)
	}
	// end::xattr-write[]

	// tag::xattr-read[]
	result, err := collection.LookupIn("hotel_1368", []gocb.LookupInSpec{
		gocb.GetSpec("audit.reviewed_by", &gocb.GetSpecOptions{IsXattr: true}),
	}, nil)
	if err != nil {
		panic(err)
	}

	var reviewer string
	err = result.ContentAt(0, &reviewer)
	if err != nil {
		panic(err)
	}
	fmt.Println(reviewer) // jsmith
	// end::xattr-read[]
}
