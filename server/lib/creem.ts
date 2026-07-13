import { Creem } from "creem";

// Test keys (creem_test_...) automatically hit Creem's test API; live keys
// (creem_...) hit prod. See .env.example for where to get a key.
export const creem = new Creem({
  apiKey: process.env.CREEM_API_KEY || "",
  server: process.env.CREEM_API_KEY?.startsWith("creem_test_") ? "test" : "prod",
});
