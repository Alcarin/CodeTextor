# CodeTextor Frontend

Vue 3 + TypeScript frontend for CodeTextor, a local-first code context provider.

## Features

- **Indexing View**: Select and index project directories
- **Search View**: Semantic code search with similarity scoring
- **Outline View**: Hierarchical file structure visualization
- **Stats View**: Project statistics and metadata

## Project Structure

```
frontend/
├── src/
│   ├── components/      # Reusable Vue components
│   ├── views/           # Main view components
│   │   ├── IndexingView.vue
│   │   ├── SearchView.vue
│   │   ├── OutlineView.vue
│   │   └── StatsView.vue
│   ├── composables/     # Vue composables
│   │   └── useNavigation.ts
│   ├── api/             # Backend API wrapper (Wails bindings)
│   │   └── backend.ts
│   ├── types/           # TypeScript type definitions
│   │   └── index.ts
│   ├── App.vue          # Root component
│   ├── main.js          # Application entry point
│   └── env.d.ts         # TypeScript declarations
├── bindings/            # Wails v3 generated bindings
├── package.json
├── tsconfig.json
├── vite.config.js
└── index.html
```

## Setup

### Prerequisites

- Node.js >= 16
- npm or yarn

### Installation

```bash
cd frontend
npm install
```

### Development

Run the development server:

```bash
npm run dev
```

This will start Vite dev server. The application will be available at the URL shown in the terminal.

**Note**: Run the application through Wails to connect the frontend to the Go backend:

```bash
cd ..
wails dev
```

### Building

Build for production:

```bash
npm run build
```

Type-check without building:

```bash
npm run type-check
```

## Current State

### Implemented

✅ Complete UI structure with 4 main views
✅ Navigation system
✅ Real Wails backend API wrapper (`src/api/backend.ts`)
✅ TypeScript type definitions
✅ Responsive dark theme UI

### TODO

⏳ Add more keyboard shortcuts
⏳ Improve error handling

See [docs/DESIGN_SYSTEM.md](../docs/DESIGN_SYSTEM.md) and [docs/DEV_GUIDE.md](../docs/DEV_GUIDE.md) for frontend architecture and development guidelines.

## Technologies

- **Vue 3** - Progressive JavaScript framework
- **TypeScript** - Type-safe JavaScript
- **Vite** - Next-generation frontend tooling
- **Wails** - Go + Web framework for desktop apps

## Code Style

- All code and comments in English
- Every function must have JSDoc comments
- Use Composition API with `<script setup>`
- Follow DEV_GUIDE.md conventions

## Contributing

Please read [docs/DEV_GUIDE.md](../docs/DEV_GUIDE.md) for development guidelines and coding conventions.

## Recommended IDE Setup

- [VS Code](https://code.visualstudio.com/) + [Volar](https://marketplace.visualstudio.com/items?itemName=Vue.volar)
