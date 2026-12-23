# 001 — Package name `@wtasnorg/ui-ts-client` does not exist

**Status**: done (resolved at setup)
**Found**: 2026-12-23, parsing the founding prompt.

The prompt asks for `vite-react-@wtasnorg/ui-ts-client`. `npm view
@wtasnorg/ui-ts-client` → 404. The actual package is **`@wtasnorg/ui`**
(v0.6.0 on npm; local repo ~/src/gh/wtasg/ui at 0.7.0 unreleased), the
TypeScript/React client library.

**Resolution**: use `@wtasnorg/ui@^0.6.0`. Peer deps required: react
^18.2||^19, react-dom, tailwindcss ^4, lucide-react ^1.94, zod ^4.
Styles: `@import "@wtasnorg/ui/styles.css";` + `@source` globs (see
~/tmp/use-wtasnorg-ui for a working reference setup).
