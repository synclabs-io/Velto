---
version: 1
slug: "desktop-src-app-routes-home-tsx"
primary_target: "desktop/src/app/routes/home.tsx"
related_targets: ["desktop/src/features/registration/index.tsx","desktop/src/app/global.css"]
---

# Registration

Mode: Operate. Platform: web inside Tauri. New registration surface in the existing DESIGN.md world; preserve DESIGN.md. User confirmed username + password and two columns, welcome left and form right. Code-led; no imagery needed. The desktop shell currently opens at 1000×600. Responsive single-column form on narrow screens.

## Direction contract

THESIS: A direct, two-field introduction to Velto; the form is the task and the greeting gives it a human context.

OWN-WORLD: Inherit DESIGN.md: void canvas, carbon welcome area, white and mist typography, fog supporting copy, Inter Variable with the prescribed OpenType features, hairline separation, 6px controls. Lime belongs only to submit.

FIRST VIEWPORT: Left 44% holds the Velto wordmark, a 48px multiline welcome and quiet footer. Right holds a 360px-wide open form with heading, username, password and submit. Both fields and submit fit at 1000×600. The welcome condenses on mobile. Physical scene: desktop messaging in ordinary indoor or evening light; use the explicitly requested dark world.

FORM: Candidate 6, selected by user: two columns, welcome left and form right. seed:68fe31e0f3e6fd74. Other options were a compact panel (7) and a centered open form (1). Decision server failed; user selected via structured question.

STORY: Type username and password, optionally reveal the password, submit, resolve inline errors. Until onRegister is provided, valid submission clearly reports local validation only. Do not send, persist, log, or imply account creation. On integration, support pending, server error and completed states. Signature interaction: password visibility changes without resetting input or moving focus; one restrained entrance for the form, with reduced-motion support.

FINISH: "unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance"
