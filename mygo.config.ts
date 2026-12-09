import { defineConfig } from 'mygo-cli'

export default defineConfig({
  icon: './resources/icon.png',
  main: './src-main',
  bindings: './src-ui/bridge.ts',
  frontendDist: './dist-ui',
  out: './dist',

  name: 'hello',
  version: '0.1.0',
  identifier: 'art.devclassic.hello',

  devUrl: 'http://localhost:5173',
  devCommand: 'bun run dev:web',
  buildCommand: 'bun run build:web',
})
