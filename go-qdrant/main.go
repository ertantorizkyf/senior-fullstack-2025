package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"sync"

	"github.com/qdrant/go-client/qdrant"
)

func main() {
	collectionName := "articles"

	// init qdrant
	client, err := qdrant.NewClient(&qdrant.Config{
		Host: "localhost",
		Port: 6334,
	})
	if err != nil {
		log.Fatal("Fail to connect to qdrant client: ", err)
	}

	// Colletion
	err = client.CreateCollection(context.Background(), &qdrant.CreateCollection{
		CollectionName: collectionName,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     4,
			Distance: qdrant.Distance_Cosine,
		}),
	})
	if err != nil {
		log.Fatal("Error while creating collection: ", err)
	}

	// Sample data
	_, err = client.Upsert(context.Background(), &qdrant.UpsertPoints{
		CollectionName: collectionName,
		Points: []*qdrant.PointStruct{
			{
				Id:      qdrant.NewIDNum(1),
				Vectors: qdrant.NewVectors(0.05, 0.61, 0.76, 0.74),
				Payload: qdrant.NewValueMap(map[string]any{"title": "Headline A"}),
			},
			{
				Id:      qdrant.NewIDNum(2),
				Vectors: qdrant.NewVectors(0.19, 0.81, 0.75, 0.11),
				Payload: qdrant.NewValueMap(map[string]any{"title": "What an Article"}),
			},
			{
				Id:      qdrant.NewIDNum(3),
				Vectors: qdrant.NewVectors(0.36, 0.55, 0.47, 0.94),
				Payload: qdrant.NewValueMap(map[string]any{"title": "Some Information"}),
			},
		},
	})
	if err != nil {
		log.Fatal("Error while upserting collection: ", err)
	}

	// Search
	searchResult, err := client.Query(context.Background(), &qdrant.QueryPoints{
		CollectionName: collectionName,
		Query:          qdrant.NewQuery(0.1, 0.2, 0.3, 0.4),
		Limit:          qdrant.PtrOf(uint64(1)),
		WithPayload:    qdrant.NewWithPayload(true),
	})
	if err != nil {
		log.Fatal("Error while searching collection: ", err)
	}

	// Showing result
	if len(searchResult) > 0 {
		title := searchResult[0].Payload["title"].GetStringValue()
		score := searchResult[0].Score
		fmt.Printf("Showing most relevant result: title: %s with score: %v", title, score)
	}

	// Create large collection
	totalVectors := 1000
	vectorLen := 128

	// Populate
	randomArticles := make([]*qdrant.PointStruct, totalVectors)
	for i := 0; i < totalVectors; i++ {
		vector := make([]float32, vectorLen)
		for j := 0; j < vectorLen; j++ {
			vector[j] = rand.Float32()
		}

		id := uint64(i) + 1
		randomArticles[0] = &qdrant.PointStruct{
			Id:      qdrant.NewIDNum(id),
			Vectors: qdrant.NewVectors(vector...),
			Payload: qdrant.NewValueMap(map[string]any{"title": "Headline " + strconv.Itoa(i)}),
		}
	}

	// Bulk Insert
	var wg sync.WaitGroup
	batchSize := 100
	errChan := make(chan error, (totalVectors+batchSize-1)/batchSize)
	for i := 0; i < len(randomArticles); i += batchSize {
		end := i + batchSize

		if end > len(randomArticles) {
			end = len(randomArticles)
		}

		wg.Add(1)
		go func(start, end int) {
			defer wg.Done()

			_, err = client.Upsert(context.Background(), &qdrant.UpsertPoints{
				CollectionName: collectionName,
				Points:         randomArticles[start:end],
			})

			if err != nil {
				errChan <- fmt.Errorf("error while upserting collection on batch %d: %v", i, err)
			}
		}(i, end)
	}

	wg.Wait()
	close(errChan)

	// Check bulk insert error
	for err := range errChan {
		if err != nil {
			fmt.Println(err)
		}
	}

	fmt.Println("GO QDRANT")
}
