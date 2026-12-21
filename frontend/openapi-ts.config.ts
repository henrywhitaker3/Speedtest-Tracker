import { defineConfig } from '@hey-api/openapi-ts'

export default defineConfig({
  input: 'http://localhost:8080/docs/schema.yaml',
  output: 'app/client',
  plugins: [{ name: '@hey-api/typescript', enums: 'javascript' }, '@hey-api/sdk']
})
