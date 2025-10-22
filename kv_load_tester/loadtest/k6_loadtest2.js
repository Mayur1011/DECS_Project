// oai_auth_test.js

import http from 'k6/http';
import { check, sleep } from 'k6';
import { SharedArray } from 'k6/data';

// --- Test Configuration ---
// This section defines the load profile.
export const options = {
    vus: 50,          // The number of virtual users to run concurrently.
    duration: '10s',  //
    thresholds: {
        'http_req_failed': ['rate<0.1'], // Fail the test if more than 1% of requests fail.
    },
};

// --- Data Preparation ---
// Load the user SUPIs from the JSON file.
// SharedArray is used to ensure the file is only read once and shared among VUs.
const users = new SharedArray('allUsers', function () {
    return JSON.parse(open('./users.json'));
});

// --- Test Logic ---
// This is the main function that each virtual user will execute repeatedly.
export default function () {
    // 1. Pick a random user from the loaded data
    const randomUserSupi = users[Math.floor(Math.random() * users.length)];

    // 2. Define the API endpoint and headers
    const url = 'http://192.168.70.138:8080/nausf-auth/v1/ue-authentications';
    const params = {
        headers: {
            'Content-Type': 'application/json',
        },
    };

    // 3. Define the request payload
    const payload = JSON.stringify({
        servingNetworkName: '5G:mnc095.mcc208.3gppnetwork.org',
        supiOrSuci: randomUserSupi, // Use the randomly selected SUPI here
    });

    // 4. Send the POST request
    const res = http.post(url, payload, params);

    // 5. Check the response
    // It's good practice to verify that the server responded correctly.
    // A successful UE authentication request typically returns a 201 Created.
    const isStatus201 = check(res, {
        'is status 201': (r) => r.status === 201,
    });

    if (!isStatus201) {
        // If the check fails, log the status code and the response body
        console.log(`Request failed! Status: ${res.status}, Body: ${res.body}`);
    }
    // Add a short sleep to simulate think time between requests.
    sleep(0.3);
}
