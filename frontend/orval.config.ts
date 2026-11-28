import { defineConfig } from 'orval'

export default defineConfig({
  risoClube: {
    input: process.env.OPENAPI_URL ?? 'http://localhost:8080/openapi.json',
    output: {
      target: './src/shared/api/generated.ts',
      mode: 'single',
      client: 'react-query',
      httpClient: 'fetch',
      override: {
        fetch: { forceSuccessResponse: true },
      },
    },
  },
})
