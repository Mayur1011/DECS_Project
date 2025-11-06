import { check } from 'k6';
import http from 'k6/http';
import { Rate, Trend } from 'k6/metrics';

// --- Test Configuration ---
// Defines how many virtual users (VUs) and for how long the test runs.
export const options = {
    vus: 9900,           // Number of concurrent virtual users
    duration: '1m',   // Test duration
    // thresholds: {
    //     http_req_failed: ['rate<0.05'],   // Fail test if >5% of requests fail
    //     http_req_duration: ['p(95)<500'], // 95% of requests should complete < 500ms
    // },
};

// --- Custom Metrics ---
const postTrend = new Trend('post_duration');
const getTrend = new Trend('get_duration');
const deleteTrend = new Trend('delete_duration');
const errorRate = new Rate('errors');

// --- Helper Functions ---
function randomString(length) {
    const chars = 'abcdefghijklmnopqrstuvwxyz0123456789';
    let result = '';
    for (let i = 0; i < length; i++) {
        result += chars.charAt(Math.floor(Math.random() * chars.length));
    }
    return result;
}

// --- Main Test Logic ---
// Each virtual user executes this function repeatedly during the test.
export default function () {
    const BASE_URL = 'http://localhost:8080';  // ⚠️ Update if your server runs on a different host/port
    const key = randomString(8);
    const value = randomString(1000);

    // --- 1️⃣ POST: Create Key-Value Pair ---
    const postPayload = JSON.stringify({ key: key, value: value });
    const postParams = { headers: { 'Content-Type': 'application/json' } };

    const postRes = http.post(`${BASE_URL}/kv-post`, postPayload, postParams);
    postTrend.add(postRes.timings.duration);

    const postOK = check(postRes, {
        'POST status is 201': (r) => r.status === 201,
    });
    if (!postOK) {
        errorRate.add(1);
        console.log(`POST failed | Status: ${postRes.status} | Body: ${postRes.body}`);
    }

    // --- 2️⃣ GET: Retrieve Key-Value Pair ---
    // const getRes = http.get(`${BASE_URL}/kv-get/${key}`);
    // getTrend.add(getRes.timings.duration);
    //
    // const getOK = check(getRes, {
    //     'GET status is 200': (r) => r.status === 200,
    //     'GET key matches': (r) => r.json('key') === key,
    // });
    // if (!getOK) {
    //     errorRate.add(1);
    //     console.log(`GET failed | Status: ${getRes.status} | Body: ${getRes.body}`);
    // }
    //
    // // --- 3️⃣ DELETE: Remove Key-Value Pair ---
    // const delRes = http.del(`${BASE_URL}/kv-delete/${key}`);
    // deleteTrend.add(delRes.timings.duration);
    //
    // const delOK = check(delRes, {
    //     'DELETE status is 200': (r) => r.status === 200,
    // });
    // if (!delOK) {
    //     errorRate.add(1);
    //     console.log(`DELETE failed | Status: ${delRes.status} | Body: ${delRes.body}`);
    // }

    // --- Sleep briefly to simulate real user "think time" ---
    // sleep(0.3);
}
