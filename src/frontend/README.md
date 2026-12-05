# SLD frontend

Svelte 5 + TypeScript + Vite UI for the SLD desktop app.

```bash
npm ci
npm run dev      # dev server with mock preview
npm run check    # type check
npm run build    # production build into dist/
```

`wailsjs/` and `dist/` are generated. Run `wails build -clean` from `src/` once
before `npm run check`; see [docs/build.md](../../docs/build.md).

UI text is English. Label content may use any Unicode script, including
Vietnamese.
