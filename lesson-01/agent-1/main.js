const service = "orders-api";

let requests = 1200;
let failed; // undefined, not 0
let region; // undefined, not ""
let healthy; // undefined, not false
let totalMs = 54321;
let bytesSent = 9_000_000_000;
let retries = 255;

retries++; // a JS number just keeps counting

const avgMs = totalMs / requests;
const errorRate = (failed / requests) * 100; // undefined / 1200

console.log("service:", service, "| division:", totalMs / requests);
console.log(`requests=${requests} failed=${failed} region=${region} healthy=${healthy}`);
console.log(`bytesSent=${bytesSent} retries=${retries}`);
console.log(`avg=${avgMs.toFixed(2)} ms, errorRate=${errorRate.toFixed(2)}%, service=${service}`);
console.log(`${totalMs} is ${typeof totalMs} | ${avgMs} is ${typeof avgMs} | ${retries} is ${typeof retries} | ${bytesSent} is ${typeof bytesSent}`);

// The same "mistakes" as in main.go. Node runs all of them without a word:
let x = "hello";
x = 42;
console.log(totalMs / avgMs, "5" * "2", "5" + 2);
