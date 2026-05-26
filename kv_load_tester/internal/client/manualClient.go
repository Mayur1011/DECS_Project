package client

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/mayur/kv_load_tester/internal/common"
)

var manualClient http.Client

func getRequest(key string) {
	resp, err := manualClient.Get(fmt.Sprintf("%s/kv-get/%s", common.ServerURL, key))
	if err != nil {
		fmt.Println("Error making GET request:", err)
		return
	}
	defer resp.Body.Close() // important to close the response body to prevent resource leaks

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("GET request failed with status code: %d\n", resp.StatusCode)
		return
	}

	var response common.Request_payload
	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		fmt.Println("Error while decoding response:", err)
		return
	}
	fmt.Printf("GET Response: %+v\n", response)
}

func postRequest(key string, value string) {}

func deleteRequest(key string) {}

func ManualRequests() {
	operationType := 0
	for {
		fmt.Println("1. GET")
		fmt.Println("2. POST")
		fmt.Println("3. DELETE")
		fmt.Print("Enter type of operation to perform: ")
		fmt.Scanln(&operationType)

		switch operationType {
		case common.GET:
			var key string
			fmt.Print("Enter key to GET: ")
			fmt.Scanln(&key)
			getRequest(key)
		case common.POST:
			var key, value string
			fmt.Print("Enter key to POST: ")
			fmt.Scanln(&key)
			fmt.Print("Enter value to POST: ")
			fmt.Scanln(&value)
			postRequest(key, value)
		case common.DELETE:
			var key string
			fmt.Print("Enter key to DELETE: ")
			fmt.Scanln(&key)
			deleteRequest(key)
		default:
			fmt.Println("Invalid operation type. Please try again.")
		}
	}

}
