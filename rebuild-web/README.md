# Rebuild Web

Adaptive Editorial Prime prototype. `/` is the Fashion + Cobalt interactive guest cover; `/plan` is a free example plan. Authentication fields do not send or store credentials. Checkout and backend integration are not connected.

## Development

Use Node 24 and npm. From this directory:

- `npm ci` installs locked dependencies.
- `npm run dev` starts the local Vite server.
- `npm run build` checks TypeScript and creates `dist`.
- `npm run lint` runs ESLint accessibility/hooks checks and TypeScript.
- `npm run format:check` checks formatting.
- `npm run test:e2e` runs Playwright. First run: `npx playwright install chromium`.

Production hosting must fall back to index.html for client routes, including /plan.

## Structure and behaviour

`src/Landing.tsx` contains the guest form and decorative CSS collage. `src/features/plan` contains plan components and mock data; `src/EditorialImage.tsx` handles unavailable images. Colours and typography live in the global CSS tokens. Image originals are in ../ui; local WebP derivatives are in public/images. Regenerate with `node prepare-images.mjs`.

`/plan?state=loading`, `empty`, or `error` previews UI states. Ready is the default. The four photo buttons assemble once using CSS. Selection reveals an example and links to /plan?goal=skin|hair|style|habits. Reduced motion disables movement. Login lives in a demo dialog.

Playwright covers form validation, navigation, dialog focus, mobile menu, mock states, reduced motion, overflow and header alignment. Screenshots are saved to artifacts at 320, 390, 768, 1440 and 1920 px. They are local review artifacts, not committed baselines.

Tooling uses TypeScript 6 and ESLint 9 for compatibility with the current accessibility and TypeScript parser plugins.

The current palette is white, cool grey, graphite and cobalt. The plan uses full-width alternating editorial spreads with one recommendation section per chapter. Each mock chapter defines explanation, three steps and today action.

## RebuildLoader

`src/RebuildLoader.tsx` provides the branded loading state. It accepts `variant`
(`dark` by default, or `light`), `size` (`sm`, `md` by default, or `lg`),
`fullscreen` (default `false`), and an optional `message`.

```tsx
import { RebuildLoader } from "./RebuildLoader";

return isGenerating ? (
  <RebuildLoader
    variant="dark"
    size="lg"
    fullscreen
    message="Создаём твой персональный план"
  />
) : (
  <PlanResult />
);
```

The caller owns operation completion and errors: unmount the loader as soon as
the operation settles. There are no timers, artificial delays, or progress values.
`/plan?state=loading` previews the fullscreen version; actual plan generation is
not connected yet. Omit `fullscreen` to embed the loader in a container.

The component reuses `BrandLogo`. CSS animates only the opacity of two reserved
dots over 2400ms, with a 400ms stagger. Reduced motion shows a static ellipsis.
The wordmark is hidden from assistive technology; the polite status announces
the message, or “Загрузка” when no message is supplied. Explicit variants use
stable brand color tokens from `colors.css`, independent of the application theme.

`tests/fixtures/loader.html` is a development-only component fixture used by
`tests/loader.spec.ts`; it is not included in the production entry point.
