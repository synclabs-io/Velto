# Authenticated chats surface

Mode: Operate. Platform: React web UI in Tauri. Extend the existing registration and DESIGN.md world; no visual system replacement. The user requested real registration, a shadcn toast and navigation into a conventional messenger screen. Confirmed: show only empty chats, no examples or demo conversations. Go responds with success, session, user. Chat APIs are not implemented.

## Direction contract

THESIS: A familiar messenger workspace with an honest empty state immediately after account creation.
OWN-WORLD: Inherit DESIGN.md: local Inter Variable, #08090a canvas, #0f1011 sidebar, neutral typography and hairline borders; #e4f222 only for the primary action, compact 6px controls.
STORY: Register against Go, map field errors, save the returned session, show one success toast and enter /chats. Search the empty list, open own profile and copy username. No fabricated conversations or fake messaging controls. Local sign-out clears this device's stored session.
FIRST VIEWPORT: A 64px navigation rail, 292px conversation list with search and empty list copy, and a quiet conversation area with a welcome message and a useful copy-username action. Profile sits at the rail's foot. At narrow widths navigation becomes a top bar and the chat list becomes a separate pane. Target 1000x600 and 390x844.
FORM: seed: none (pinned). Existing app extension using the user's requested familiar messenger structure and explicit empty-only content; registration composition remains intact. API integration is code-led.
FINISH: "unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance"
