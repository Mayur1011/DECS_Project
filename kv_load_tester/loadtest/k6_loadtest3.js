/**
 * k6 Load Test Suite — HTTP Key-Value Store (DECS Project)
 *
 * Tests four distinct scenarios against your system architecture:
 *   1. smoke       — sanity check: every CRUD op exercised once
 *   2. load        — steady-state realistic traffic (80/15/5 read/write/delete)
 *   3. stress      — progressive ramp to find your breaking point
 *   4. cache_hit   — tiny key pool to hammer the LRU and measure cache efficiency
 *
 * Run a single scenario:
 *   k6 run --env SCENARIO=smoke kv_loadtest.js
 *   k6 run --env SCENARIO=load  kv_loadtest.js
 *   k6 run --env SCENARIO=stress kv_loadtest.js
 *   k6 run --env SCENARIO=cache_hit kv_loadtest.js
 *
 * Run all scenarios sequentially (default):
 *   k6 run kv_loadtest.js
 *
 * Override defaults:
 *   k6 run --env BASE_URL=http://localhost:9090 --env KEY_POOL=500 kv_loadtest.js
 */

import http from "k6/http";
import { check, group, sleep } from "k6";
import { Counter, Rate, Trend } from "k6/metrics";
import { randomIntBetween } from "https://jslib.k6.io/k6-utils/1.4.0/index.js";

// ─────────────────────────────────────────────────────────────────────────────
// Config — override via --env flags
// ─────────────────────────────────────────────────────────────────────────────
const BASE_URL = __ENV.BASE_URL || "http://localhost:8080";
const KEY_POOL = parseInt(__ENV.KEY_POOL || "300"); // key universe size
const SEED_SIZE = parseInt(__ENV.SEED_SIZE || "100"); // keys inserted in setup()
const CACHE_POOL = 20; // tiny pool used in cache_hit scenario

// ─────────────────────────────────────────────────────────────────────────────
// Custom metrics
// Purpose: split latency per operation type so you can see each independently
// in the k6 summary and in Grafana/InfluxDB if you hook those up.
// ─────────────────────────────────────────────────────────────────────────────
const getLatency = new Trend("kv_get_ms", true);
const postLatency = new Trend("kv_post_ms", true);
const deleteLatency = new Trend("kv_delete_ms", true);

// Tracks how often a GET comes back fast enough to be a cache hit.
// Heuristic: < 3 ms round-trip almost certainly never touched Postgres.
const cacheHits = new Counter("kv_cache_hits");
const cacheMisses = new Counter("kv_cache_misses");

// Per-operation error rates let you see which endpoint is failing under stress.
const getErrors = new Rate("kv_get_errors");
const postErrors = new Rate("kv_post_errors");
const deleteErrors = new Rate("kv_delete_errors");

// ─────────────────────────────────────────────────────────────────────────────
// SLO thresholds
// Adjust these to match your actual performance expectations.
// ─────────────────────────────────────────────────────────────────────────────

const allScenarios = {
  // ── 1. Smoke ────────────────────────────────────────────────────────────
  smoke: {
    executor: "per-vu-iterations",
    vus: 1,
    iterations: 1,
    maxDuration: "30s",
    tags: { scenario: "smoke" },
    env: { SCENARIO: "smoke" },
    startTime: "0s",
    gracefulStop: "5s",
  },

  // ── 2. Load — realistic steady-state ───────────────────────────────────
  load: {
    executor: "ramping-vus",
    startVUs: 0,
    stages: [
      { duration: "30s", target: 25 }, // ramp up
      { duration: "2m", target: 25 }, // hold
      { duration: "20s", target: 0 }, // ramp down
    ],
    tags: { scenario: "load" },
    env: { SCENARIO: "load" },
    startTime: "35s",
    gracefulStop: "10s",
  },

  // ── 3. Stress — find the breaking point ────────────────────────────────
  stress: {
    executor: "ramping-vus",
    startVUs: 0,
    stages: [
      { duration: "30s", target: 50 },
      { duration: "30s", target: 100 },
      { duration: "30s", target: 150 },
      { duration: "30s", target: 200 },
      { duration: "30s", target: 250 },
      { duration: "30s", target: 300 },
      { duration: "30s", target: 350 },
      { duration: "30s", target: 400 },
      { duration: "30s", target: 450 },
      { duration: "30s", target: 500 },
      { duration: "30s", target: 0 },
    ],
    tags: { scenario: "stress" },
    env: { SCENARIO: "stress" },
    startTime: "4m",
    gracefulStop: "15s",
  },

  // ── 4. Cache-hit — validates your LRU is actually working ──────────────
  // Uses a tiny key pool (CACHE_POOL=20) so the LRU should hold everything.
  // Watch kv_cache_hits vs kv_cache_misses in the output.
  // Also validates consistent hashing: same key → same node → same cache.
  cache_hit: {
    executor: "constant-arrival-rate",
    rate: 300, // 300 req/s
    timeUnit: "1s",
    duration: "1m",
    preAllocatedVUs: 30,
    maxVUs: 60,
    tags: { scenario: "cache_hit" },
    env: { SCENARIO: "cache_hit" },
    startTime: "7m",
    gracefulStop: "10s",
  },
};

const selectedScenario = __ENV.SCENARIO;

export const options = {
  thresholds: {
    kv_get_ms: ["p(95)<100", "p(99)<300"], // cache-assisted reads should be fast
    kv_post_ms: ["p(95)<400", "p(99)<800"], // writes hit Postgres, so more slack
    kv_delete_ms: ["p(95)<400", "p(99)<800"],

    kv_get_errors: ["rate<0.01"],
    kv_post_errors: ["rate<0.01"],
    kv_delete_errors: ["rate<0.01"],

    http_req_failed: ["rate<0.01"],
    http_req_duration: ["p(99)<1000"],
  },

  scenarios: selectedScenario
    ? {
        [selectedScenario]: {
          ...allScenarios[selectedScenario],
          startTime: "0s",
          env: {
            ...(allScenarios[selectedScenario].env || {}),
            SCENARIO: selectedScenario,
          },
        },
      }
    : allScenarios,
};

// ─────────────────────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────────────────────
const JSON_HEADERS = { "Content-Type": "application/json" };
http.setResponseCallback(http.expectedStatuses(200, 201, 404));

/** Pick a random key from the pool */
function rkey(pool) {
  return `key_${randomIntBetween(1, pool)}`;
}

/** Random alphanumeric value, variable length */
function rvalue() {
  const chars = "abcdefghijklmnopqrstuvwxyz0123456789";
  const len = randomIntBetween(8, 48);
  let out = "";
  for (let i = 0; i < len; i++) {
    out += chars[randomIntBetween(0, chars.length - 1)];
  }
  return out;
}

// ─────────────────────────────────────────────────────────────────────────────
// CRUD wrappers — each records its own latency/error metrics
// ─────────────────────────────────────────────────────────────────────────────
function kvGet(key) {
  const res = http.get(`${BASE_URL}/kv-get/${key}`, { tags: { op: "get" } });

  getLatency.add(res.timings.duration);
  const failed = res.status >= 400 && res.status !== 404;
  getErrors.add(failed);

  check(res, {
    "GET: 200 or 404": (r) => r.status === 200 || r.status === 404,
  });

  // Cache hit heuristic: sub-3 ms almost certainly served from the in-process LRU.
  // You can tune this threshold based on your local network RTT.
  if (res.status === 200) {
    if (res.timings.duration < 3) {
      cacheHits.add(1);
    } else {
      cacheMisses.add(1);
    }
  }

  return res;
}

function kvPost(key, value) {
  const body = JSON.stringify({ key, value });
  const res = http.post(`${BASE_URL}/kv-post`, body, {
    headers: JSON_HEADERS,
    tags: { op: "post" },
  });

  postLatency.add(res.timings.duration);
  postErrors.add(res.status >= 400);

  check(res, {
    "POST: 2xx": (r) => r.status >= 200 && r.status < 300,
  });

  return res;
}

function kvDelete(key) {
  const res = http.del(`${BASE_URL}/kv-delete/${key}`, null, {
    tags: { op: "delete" },
  });

  deleteLatency.add(res.timings.duration);
  deleteErrors.add(res.status >= 400 && res.status !== 404);

  check(res, {
    "DELETE: 2xx or 404": (r) => r.status < 300 || r.status === 404,
  });

  return res;
}

// ─────────────────────────────────────────────────────────────────────────────
// Setup — seed the store before load begins
// Runs once before any VU starts. Inserts SEED_SIZE keys so GETs have data.
// ─────────────────────────────────────────────────────────────────────────────
export function setup() {
  console.log(`[setup] Seeding ${SEED_SIZE} keys at ${BASE_URL} …`);
  for (let i = 1; i <= SEED_SIZE; i++) {
    const res = kvPost(`key_${i}`, rvalue());
    if (res.status >= 400) {
      console.warn(`[setup] Failed to seed key_${i}: HTTP ${res.status}`);
    }
  }
  console.log("[setup] Seeding complete.");
}

// ─────────────────────────────────────────────────────────────────────────────
// Scenario implementations
// ─────────────────────────────────────────────────────────────────────────────

/**
 * Smoke — exercises every operation exactly once and validates correctness.
 * The only scenario that checks response body content.
 */
function runSmoke() {
  const key = `smoke_${Date.now()}`;
  const val = "smoke_test_value_42";

  group("smoke: POST", () => {
    const res = kvPost(key, val);
    check(res, {
      "smoke POST succeeded": (r) => r.status >= 200 && r.status < 300,
    });
  });
  sleep(0.3);

  group("smoke: GET (expect hit)", () => {
    const res = kvGet(key);
    check(res, {
      "smoke GET is 200": (r) => r.status === 200,
      "smoke GET body contains val": (r) => r.body && r.body.includes(val),
    });
  });
  sleep(0.3);

  group("smoke: DELETE", () => {
    const res = kvDelete(key);
    check(res, { "smoke DELETE is 2xx": (r) => r.status < 300 });
  });
  sleep(0.3);

  group("smoke: GET after DELETE (expect 404)", () => {
    const res = kvGet(key);
    check(res, { "smoke GET after DELETE is 404": (r) => r.status === 404 });
  });
  sleep(0.5);
}

/**
 * Mixed workload — 80 % reads / 15 % writes / 5 % deletes.
 * This mirrors realistic KV store access patterns and exercises your
 * consistent hashing: the same key always lands on the same node,
 * maximising the LRU hit rate on the read-heavy path.
 */
function runMixed(pool) {
  const roll = Math.random();

  if (roll < 0.8) {
    group("GET", () => {
      kvGet(rkey(pool));
    });
    sleep(randomIntBetween(50, 150) / 1000);
  } else if (roll < 0.95) {
    group("POST", () => {
      kvPost(rkey(pool), rvalue());
    });
    sleep(randomIntBetween(80, 200) / 1000);
  } else {
    group("DELETE", () => {
      kvDelete(rkey(pool));
    });
    sleep(randomIntBetween(80, 200) / 1000);
  }
}

/**
 * Cache-hit workload — pure GETs over a tiny key pool (default 20 keys).
 * After the first pass through the pool, the LRU on every node should hold
 * all 20 entries. Subsequent reads should be sub-millisecond (cache hit).
 *
 * What to look for in the output:
 *   • kv_cache_hits / kv_cache_misses ratio should be very high (>90 %)
 *   • kv_get_ms p95 should be extremely low (< 5 ms)
 *   • If p95 stays high, your LRU capacity or consistent-hashing routing
 *     may not be working as expected.
 */
function runCacheHit() {
  group("cache GET", () => {
    kvGet(rkey(CACHE_POOL));
  });
  // No sleep — arrival-rate executor manages pacing externally
}

export default function () {
  const scenario = __ENV.SCENARIO || "load";

  switch (scenario) {
    case "smoke":
      runSmoke();
      break;
    case "stress":
      runMixed(KEY_POOL);
      break;
    case "cache_hit":
      runCacheHit();
      break;
    default:
      runMixed(KEY_POOL);
      break;
  }
}
