decision: Use the released project manifests and the current VitePlus CLI for upgrade checks. A freshly scaffolded app takes its catalog from the installed CLI and cannot establish the starting state of an existing consumer.
friction: sv's initial Svelte range retained 5.60.2 even on a fresh install after 5.61.0 shipped. Pin the compiler in the add-on and inspect the resolved package in each scaffold.
correction: Kit 3.2.1 introduced the document byte hash. Kit 3.4.1 checks hyperlink pings and adds Accept to Vary after application headers. The pre-fix handler returned 200 on a cross-origin ping and lost Accept on both 503 responses.
decision: Storybook 11 no longer declares the old VitePlus peer. Only existing Storybook 10.6.2 consumers need the scoped compatibility rule.
