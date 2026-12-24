package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/couchbase/gocb/v2"
)

func Example_subdocMutateinArrays() {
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

	var hotel1368 interface{}
	b, err := os.ReadFile("hotel_1368.json")
	if err != nil {
		panic(err)
	}

	err = json.Unmarshal(b, &hotel1368)
	if err != nil {
		panic(err)
	}

	_, err = collection.Upsert("hotel_1368", hotel1368, nil)
	if err != nil {
		panic(err)
	}

	// Array Append
	// #tag::mutateInArrayAppend[]
	mops := []gocb.MutateInSpec{
		gocb.ArrayAppendSpec("public_likes", "Mike Rutherford", nil),
	}
	arrayAppendResult, err := collection.MutateIn("hotel_1368", mops, &gocb.MutateInOptions{})
	if err != nil {
		panic(err)
	}
	// public_likes is now ["Georgette Rutherford V", ..., "Laila Ernser", "Mike Rutherford"]
	// #end::mutateInArrayAppend[]
	fmt.Println(arrayAppendResult.Cas())

	// Array Prepend
	// #tag::mutateInArrayPrepend[]
	mops = []gocb.MutateInSpec{
		gocb.ArrayPrependSpec("public_likes", "John Smith", nil),
	}
	arrayPrependResult, err := collection.MutateIn("hotel_1368", mops, &gocb.MutateInOptions{})
	if err != nil {
		panic(err)
	}
	// public_likes is now ["John Smith", "Georgette Rutherford V", ...]
	// #end::mutateInArrayPrepend[]
	fmt.Println(arrayPrependResult.Cas())

	// Array Doc
	// #tag::mutateInArrayDoc[]
	upsertDocResult, err := collection.Upsert("my_array", []int{}, nil)
	if err != nil {
		panic(err)
	}

	mops = []gocb.MutateInSpec{
		gocb.ArrayAppendSpec("", "some element", &gocb.ArrayAppendSpecOptions{}),
	}
	arrayAppendRootResult, err := collection.MutateIn("my_array", mops, &gocb.MutateInOptions{
		Cas: upsertDocResult.Cas(),
	})
	if err != nil {
		panic(err)
	}
	// the document my_array is now ["some element"]
	// #end::mutateInArrayDoc[]
	fmt.Println(arrayAppendRootResult.Cas())

	// Array Multiples
	// #tag::mutateInArrayDocMulti[]
	mops = []gocb.MutateInSpec{
		gocb.ArrayAppendSpec("", []string{"elem1", "elem2", "elem3"}, &gocb.ArrayAppendSpecOptions{
			HasMultiple: true, // this signifies that the value is multiple array elements rather than one
		}),
	}
	multiArrayAppendResult, err := collection.MutateIn("my_array", mops, &gocb.MutateInOptions{})
	if err != nil {
		panic(err)
	}
	// the document my_array is now ["some_element", "elem1", "elem2", "elem3"]
	// #end::mutateInArrayDocMulti[]
	fmt.Println(multiArrayAppendResult.Cas())

	// Array Multiples as one element
	// #tag::mutateInArrayDocMultiSingle[]
	mops = []gocb.MutateInSpec{
		gocb.ArrayAppendSpec("", []string{"elem1", "elem2", "elem3"}, &gocb.ArrayAppendSpecOptions{}),
	}
	singleArrayAppendResult, err := collection.MutateIn("my_array", mops, &gocb.MutateInOptions{})
	if err != nil {
		panic(err)
	}
	// the document my_array is now ["some_element", "elem1", "elem2", "elem3", ["elem1", "elem2", "elem3"]]
	// #end::mutateInArrayDocMultiSingle[]
	fmt.Println(singleArrayAppendResult.Cas())

	// Array multiple specs
	// #tag::mutateInArrayAppendMulti[]
	mops = []gocb.MutateInSpec{
		gocb.ArrayAppendSpec("", "elem1", &gocb.ArrayAppendSpecOptions{}),
		gocb.ArrayAppendSpec("", "elem2", &gocb.ArrayAppendSpecOptions{}),
		gocb.ArrayAppendSpec("", "elem3", &gocb.ArrayAppendSpecOptions{}),
	}
	individualArrayAppendResult, err := collection.MutateIn("my_array", mops, &gocb.MutateInOptions{})
	if err != nil {
		panic(err)
	}
	// #end::mutateInArrayAppendMulti[]
	fmt.Println(individualArrayAppendResult.Cas())

	// Array Create document path
	// #tag::mutateInArrayAppendCreatePath[]
	// Create an empty document so that MutateIn can create the path.
	_, err = collection.Upsert("my_object", map[string]interface{}{}, nil)
	if err != nil {
		panic(err)
	}

	mops = []gocb.MutateInSpec{
		gocb.ArrayAppendSpec("some.array", []string{"Hello", "World"}, &gocb.ArrayAppendSpecOptions{
			HasMultiple: true,
			CreatePath:  true,
		}),
	}
	createPathResult, err := collection.MutateIn("my_object", mops, &gocb.MutateInOptions{})
	if err != nil {
		panic(err)
	}
	// #end::mutateInArrayAppendCreatePath[]
	fmt.Println(createPathResult.Cas())

	// Array Add Unique
	// #tag::mutateInArrayAddUnique[]
	mops = []gocb.MutateInSpec{
		gocb.ArrayAddUniqueSpec("public_likes", "Terry Smith", &gocb.ArrayAddUniqueSpecOptions{}),
	}
	arrayAddUniqueResult, err := collection.MutateIn("hotel_1368", mops, &gocb.MutateInOptions{})
	if err != nil {
		panic(err)
	}

	mops = []gocb.MutateInSpec{
		gocb.ArrayAddUniqueSpec("public_likes", "Terry Smith", &gocb.ArrayAddUniqueSpecOptions{}),
	}
	_, err = collection.MutateIn("hotel_1368", mops, &gocb.MutateInOptions{})
	fmt.Println(errors.Is(err, gocb.ErrPathExists)) // true
	// #end::mutateInArrayAddUnique[]
	fmt.Println(arrayAddUniqueResult.Cas())

	// Array Add Insert
	// #tag::mutateInArrayInsert[]
	mops = []gocb.MutateInSpec{
		gocb.ArrayInsertSpec("some.array[1]", "Cruel", &gocb.ArrayInsertSpecOptions{}),
	}
	arrayInsertResult, err := collection.MutateIn("my_object", mops, &gocb.MutateInOptions{})
	if err != nil {
		panic(err)
	}
	// The value at some.array is now [Hello, Cruel, World]
	// #end::mutateInArrayInsert[]
	fmt.Println(arrayInsertResult.Cas())

	// Array Replace
	// #tag::mutateInArrayReplace[]
	mops = []gocb.MutateInSpec{
		gocb.ReplaceSpec("public_likes[0]", "Mike Rutherford", nil),
	}
	arrayReplaceResult, err := collection.MutateIn("hotel_1368", mops, &gocb.MutateInOptions{})
	if err != nil {
		panic(err)
	}
	// #end::mutateInArrayReplace[]
	fmt.Println(arrayReplaceResult.Cas())

	if err := cluster.Close(nil); err != nil {
		panic(err)
	}
}
