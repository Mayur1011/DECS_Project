package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

const (
	GET    = 1
	POST   = 2
	DELETE = 3
	UPDATE = 4
)

type request_payload struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type response_payload struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Source string `json:"source"`
}

const server_url = "http://localhost:8080"

var client http.Client

var wait_group sync.WaitGroup

// type Set struct {
// 	m map[string]struct{}
// 	sync.RWMutex
// }

// var key_set = Set{m: make(map[string]struct{})}

var no_of_db_entries int = 0

func get_request(key string) {
	resp, err := client.Get(fmt.Sprintf("%s/kv-get/%s", server_url, key))
	if err != nil {
		fmt.Println("Error making GET request:", err)
		return
	}
	defer resp.Body.Close()

	var response response_payload
	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		fmt.Println("Error while decoding response:", err)
	}
	fmt.Printf("GET Response: %+v\n", response)
}

func post_request(key string, value string) {
	payload := request_payload{
		Key:   key,
		Value: value,
	}
	json_payload, err := json.Marshal(payload)
	if err != nil {
		fmt.Println("Error while marshalling payload:", err)
		return
	}

	resp, err := client.Post(fmt.Sprintf("%s/kv-post", server_url), "application/json",
		bytes.NewBuffer(json_payload))
	if err != nil {
		fmt.Println("Error making POST request:", err)
		return
	}
	defer resp.Body.Close()

	var response map[string]string
	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		fmt.Println("Error while decoding response:", err)
	}
	// fmt.Printf("POST Response: %+v\n", response)
	fmt.Printf("POST Response: {Key: %s, Message: %s}\n", response["key"], response["message"])
}

func delete_request(key string) {
	req, err := http.NewRequest("DELETE", fmt.Sprintf("%s/kv-delete/%s", server_url, key), nil)
	if err != nil {
		fmt.Println("Error creating DELETE request:", err)
		return
	}

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error making DELETE request:", err)
		return
	}
	defer resp.Body.Close()

	var response map[string]string
	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		fmt.Println("Error while decoding response:", err)
	}
	// fmt.Printf("DELETE Response: %+v\n", response)
	fmt.Printf("DELETE Response: {Key: %s, Message: %s}\n", response["key"], response["message"])
}

func handle_client(threadID int, num_requests int, operation_type int) {
	defer wait_group.Done()

	rand.Seed(time.Now().UnixNano())

	for i := 0; i < num_requests; i++ {
		switch operation_type {
		case GET:
			// random key from range [0, no_of_db_entries)]
			key := fmt.Sprintf("%d", rand.Intn(no_of_db_entries))
			get_request(key)
		case POST:
			key := fmt.Sprintf("%d_%d", threadID, i)
			value := fmt.Sprintf("%d_%d", threadID, i)
			post_request(key, value)
		case DELETE:
			key := fmt.Sprintf("%d", rand.Intn(no_of_db_entries))
			delete_request(key)
		case UPDATE:
			// Implement UPDATE request handling here
		default:
			break
		}
	}
}

func start(operation_type int) {
	num_user := 100
	num_requests_per_client := 1
	fmt.Print("Enter number of clients : ")
	fmt.Scanln(&num_user)
	fmt.Print("Enter number of requests per client : ")
	fmt.Scanln(&num_requests_per_client)

	switch operation_type {
	case GET:
		no_of_db_entries = num_user * num_requests_per_client
		fmt.Println("Populating database with initial entries...")
		for i := 0; i < no_of_db_entries; i++ {
			key := fmt.Sprintf("%d", i)
			value := fmt.Sprintf("%d", i)
			post_request(key, value)
		}
		fmt.Println("Performing GET operation")
		for i := 0; i < num_user; i++ {
			wait_group.Add(1)
			go handle_client(i, num_requests_per_client, GET)
		}
		wait_group.Wait()
	case POST:
		fmt.Println("Performing POST operation")
		for i := 0; i < num_user; i++ {
			wait_group.Add(1)
			go handle_client(i, num_requests_per_client, POST)
		}
		wait_group.Wait()
	case DELETE:
		no_of_db_entries = num_user * num_requests_per_client
		fmt.Println("Populating database with initial entries...")
		for i := 0; i < no_of_db_entries; i++ {
			key := fmt.Sprintf("%d", i)
			value := fmt.Sprintf("%d", i)
			post_request(key, value)
		}
		fmt.Println("Performing DELETE operation")
		for i := 0; i < num_user; i++ {
			wait_group.Add(1)
			go handle_client(i, num_requests_per_client, DELETE)
		}
		wait_group.Wait()
		// case UPDATE:
		// 	fmt.Println("Performing UPDATE operation")
		// 	for i := 0; i < num_user; i++ {
		// 		wait_group.Add(1)
		// 		go handle_client(i, num_requests_per_client, UPDATE)
		// 	}
		// 	wait_group.Wait()
	default:
		break
	}
}

func main() {

	operation_type := 0

	for {

		fmt.Println("1. GET")
		fmt.Println("2. POST")
		// fmt.Println("3. UPDATE")
		fmt.Println("3. DELETE")
		fmt.Print("Enter the type of operations to perform:")
		fmt.Scanln(&operation_type)

		if operation_type < 1 || operation_type > 3 {
			break
		}

		start(operation_type)

	}
}
