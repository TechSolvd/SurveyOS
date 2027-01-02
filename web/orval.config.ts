import { defineConfig } from "orval";

export default defineConfig({
  surveyos: {
    input: {
      target: "../api/openapi.yaml",
    },
    output: {
      mode: "single",
      target: "./src/api.gen.ts",
      client: "react-query",
      httpClient: "fetch",
      mock: false,
    },
  },
});
