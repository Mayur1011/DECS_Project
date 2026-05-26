package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"sync"

	"github.com/mayur/kv_load_tester/internal/common"
)

var automateClient http.Client

var wait_group sync.WaitGroup

// type Set struct {
// 	m map[string]struct{}
// 	sync.RWMutex
// }

// var key_set = Set{m: make(map[string]struct{})}

var no_of_db_entries int = 0

func get_request(key string) {
	resp, err := automateClient.Get(fmt.Sprintf("%s/kv-get/%s", common.ServerURL, key))
	if err != nil {
		fmt.Println("Error making GET request:", err)
		return
	}
	defer resp.Body.Close()

	var response common.Response_payload
	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		fmt.Println("Error while decoding response:", err)
	}
	fmt.Printf("GET Response: %+v\n", response)
}

func post_request(key string, value string) {
	payload := common.Request_payload{
		Key:   key,
		Value: value,
	}
	json_payload, err := json.Marshal(payload)
	if err != nil {
		fmt.Println("Error while marshalling payload:", err)
		return
	}

	resp, err := automateClient.Post(fmt.Sprintf("%s/kv-post", common.ServerURL), "application/json",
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
	req, err := http.NewRequest("DELETE", fmt.Sprintf("%s/kv-delete/%s", common.ServerURL, key), nil)
	if err != nil {
		fmt.Println("Error creating DELETE request:", err)
		return
	}

	resp, err := automateClient.Do(req)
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

	for i := 0; i < num_requests; i++ {
		switch operation_type {
		case common.GET:
			// random key from range [0, no_of_db_entries)]
			key := fmt.Sprintf("%d", rand.IntN(no_of_db_entries))
			get_request(key)
		case common.POST:
			key := fmt.Sprintf("%d_%d", threadID, i)
			value := fmt.Sprintf("%d_%d", threadID, i)
			post_request(key, value)
		case common.DELETE:
			key := fmt.Sprintf("%d", rand.IntN(no_of_db_entries))
			delete_request(key)
		case common.UPDATE:
			// Implement UPDATE request handling here
		default:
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
	case common.GET:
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
			go handle_client(i, num_requests_per_client, common.GET)
		}
		wait_group.Wait()
	case common.POST:
		fmt.Println("Performing POST operation")
		for i := 0; i < num_user; i++ {
			wait_group.Add(1)
			go handle_client(i, num_requests_per_client, common.POST)
		}
		wait_group.Wait()
	case common.DELETE:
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
			go handle_client(i, num_requests_per_client, common.DELETE)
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

func AutomateRequests() {

	operation_type := 0

	for {

		fmt.Println("1. GET")
		fmt.Println("2. POST")
		// fmt.Println("3. UPDATE")
		fmt.Println("3. DELETE")
		fmt.Print("Enter the type of operation to perform:")
		fmt.Scanln(&operation_type)

		if operation_type < 1 || operation_type > 3 {
			break
		}

		start(operation_type)
	}
}
