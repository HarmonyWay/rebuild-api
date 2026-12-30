# Rebuild Web

Digital Identity / Digital Lime prototype. `/` is the interactive guest entry; `/plan` is the Bento overview of a free example plan. Authentication fields do not send or store credentials. Checkout and backend integration are not connected.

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

`src/Landing.tsx` contains the guest goal selector and demo sign-in dialog. `src/features/home` contains the application shell, overview components, and typed demo model. `src/features/plan` contains detailed recommendations and mock data; `src/EditorialImage.tsx` handles unavailable images. Colours, typography and geometry use centralized tokens. Image originals are in ../ui; local WebP derivatives are in public/images. Regenerate with `node prepare-images.mjs`.

`/plan?state=loading`, `empty`, or `error` previews UI states. Ready is the default. The four photo buttons assemble once using CSS. Selection reveals an example and links to /plan?goal=skin|hair|style|habits. Reduced motion disables movement. Login lives in a demo dialog.

Playwright covers form validation, navigation, dialog focus, mobile menu, mock states, reduced motion, overflow and header alignment. Screenshots are saved to artifacts at 320, 390, 768, 1440 and 1920 px. They are local review artifacts, not committed baselines.

Tooling uses TypeScript 6 and ESLint 9 for compatibility with the current accessibility and TypeScript parser plugins.

The overview uses Digital Lime, Soft Canvas, white and Carbon Black. Existing detailed recommendations remain reachable at `/plan?goal=skin|hair|style|habits#<goal>-recommendation`; `/plan?view=details#chapters` opens all chapters. The existing dark theme and its switch remain available; no new theme has been introduced.

## Home screen

The main screen follows `../docs/main-screen.md` and the supplied desktop/mobile
references. Figma MCP was unavailable and the Figma link could not be opened.

- `HomePage` accepts a discriminated `HomeState`, an optional profile, and retry /
  questionnaire callbacks. It renders loading, empty, error, free-ready and
  purchased-plan states without owning requests or payments.
- `AppShell` supplies desktop navigation, a mobile disclosure menu, Escape and
  focus handling, a skip link and a read-only profile dialog. Existing routes
  remain intact. Guest `/` is preserved; `/plan` is the overview.
- `src/components/ui.tsx` provides Button, ButtonLink, NavItem, Chip and BentoCard.
  Shared spacing, radii, control heights and typography sizes are in `geometry.css`.
- `demoHomePlan` is an explicit typed example derived from existing chapter data.
  No authenticated identity is fabricated: the default greeting is “Привет!”.
  An adapter can supply `profile.displayName` when a profile source exists.
- A purchased model supplies its actual detail link; the preview CTA opens the
  explanatory dialog and never blocks free recommendations. No purchase
  or questionnaire route is invented. Without a questionnaire handler, the empty
  demo offers the existing plan example. Error retry reloads the preview page;
  a future data adapter can supply its actual retry operation.

All photos are existing local WebP assets. A notebook/coffee photo matching the
reference is not present; habits currently reuses the existing exercise photo.
No remote image URLs or generated photos were added.

`tests/home.spec.ts` checks widths 320, 390, 768, 1024 and 1440, navigation,
keyboard focus, model-driven profile/purchase states, recovery callbacks and
image geometry before loading. Local screenshots are `artifacts/home-<width>.png`.
`tests/fixtures/home.html` exercises injected states only and is not shipped in
the production entry point.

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
