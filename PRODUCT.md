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
- The backend will be implemented and connected later. This iteration validates locally and must not claim an account was created.
- Username and password policies are provisional frontend rules until the backend contract is available.
- Broader audience, authentication flows, and account recovery remain undecided.

## Brand Commitments

Follow the existing root `DESIGN.md` without replacing its visual system. Current conversation and initial interface language are Russian.
