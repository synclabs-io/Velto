# Velto

<!-- impeccable:product-schema 1 -->

## Platform

web

## Product Purpose

Velto is a messenger with a Tauri desktop client and a Go backend.

## Operating Context

The initialized desktop application lives in `desktop/` and uses React, TypeScript, Tailwind CSS, shadcn/ui, Zod, and React Hook Form. Rust provides the Tauri desktop shell.

## Capabilities and Constraints

- The first requested surface is registration with username and password, as confirmed by the user.
- The Go backend in `server/` implements `POST /api/v1/auth/register`, returning `success`, `session` (opaque token), and `user`.
- Registration navigates to an authenticated chat screen and shows a success toast only after the API confirms account creation.
- The user confirmed the chat screen must be empty, without sample conversations. Chat search, messaging and contact APIs remain future work.
- Current server rules: username 3–32 ASCII letters/digits/underscore; password 15–128 Unicode code points.
- The user chose frontend localStorage for persistence in this iteration. Passwords must not be persisted. Local sign-out clears client state; server-side revocation is not implemented.
- Broader audience, authentication flows, and account recovery remain undecided.

## Brand Commitments

Follow the existing root `DESIGN.md` without replacing its visual system. Current conversation and initial interface language are Russian.
