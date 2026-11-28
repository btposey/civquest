# Gameplay specifications

One Gherkin file per feature, describing the behavior we **want** in the game. They are written in
game terms, with no code names, so they stay true when the implementation changes. Nothing runs
them yet.

Each rule or scenario carries a status tag. Tags describe 2026-11-28 and need updating with the work.

| Tag | Meaning |
|---|---|
| `@built` | implemented and covered by tests; it may not have been seen in a play test |
| `@partial` | implemented in part, or with a known fault |
| `@planned` | agreed, not implemented |
| `@to-confirm` | a proposal or an unresolved conflict, awaiting a decision |

Comments name the tracking issue (`bd show <id>`). A change in desired behavior is made here as
well as in the issue.
