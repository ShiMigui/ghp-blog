# AGENTS.md

Mandatory engineering instructions for every human or coding agent
working in this repository. Read this file before inspecting or
modifying the project.

## 1. Project priorities

1.  Verify GHP behavior from its actual source code, tests, and
    examples.
2.  Preserve domain independence from frameworks and infrastructure.
3.  Avoid duplicated functionality and unnecessary abstractions.
4.  Deliver tested, secure, accessible, visually consistent features.
5.  Keep pull requests focused and implementation incremental.

The root `README.md` is the project specification and final project
report. Update it when project behavior or architecture changes
materially, and complete its final report during the last planned issue.

## 2. Language policy

-   All source code, identifiers, variable names, type names, function
    names, comments, commit messages, PR titles/descriptions,
    environment variables, configuration keys, and database identifiers
    must be in English.
-   Blog articles, seed editorial content, and reader-facing educational
    posts must be written in Brazilian Portuguese.
-   User-facing interface text should be Brazilian Portuguese unless a
    specific product requirement says otherwise.
-   Do not translate code identifiers into Portuguese.

## 3. No duplication

Before creating an entity, Value Object, repository, application
service, handler, middleware, template, partial, JavaScript module, SCSS
component, helper, or configuration entry:

1.  Search the repository for an existing equivalent.
2.  Check whether the existing implementation can be extended.
3.  Reuse existing types and design tokens when appropriate.
4.  Add a new abstraction only when it represents a distinct
    responsibility.

Never duplicate business rules, validation, SQL mapping, template
markup, styles, or frontend behavior. Do not create parallel
implementations of an existing feature. Do not add a dependency for
functionality already provided by an existing dependency.

## 4. GHP must be verified, not guessed

GHP is the authoritative reference for its own APIs and syntax.

Before implementing or changing GHP integration:

-   Inspect the framework source, tests, and examples.
-   Verify routing and request handling.
-   Verify template registration and rendering.
-   Verify `<go:require>` syntax and partial resolution.
-   Verify template data passing and escaping behavior.
-   Verify static asset handling and error behavior.

Never invent a `<go:...>` directive, template syntax, handler API, or
framework convention. Do not claim a capability exists until it has been
verified.

### GHP frontend organization

Treat GHP's route-oriented page model as conceptually similar to the
Next.js App Router, but do not assume that GHP supports Next.js syntax or
special filenames.

-   `app/` owns route-specific server-rendered pages and shared layouts,
    following GHP's actual routing conventions.
-   `components/` owns reusable page-level UI components.
-   `partials/` owns reusable template fragments included with
    `<go:require>`.
-   `public/` owns browser-served static assets.
-   `styles/` owns SCSS source; compiled CSS belongs in `public/`.
-   `scripts/` owns small vanilla JavaScript modules.
-   `internal/application/` is backend-only: use cases and orchestration.
    Never place page templates, UI components, or frontend route files
    there.
-   Backend domain and application code must not depend on GHP.
-   GHP pages may depend on application interfaces/use cases through
    explicit composition and page data. Keep business rules out of
    templates and route/page code.

The directory tree in README is conceptual. Verify dynamic route syntax,
route groups, layouts, error pages, template extensions, and
`<go:require>` resolution from GHP source/tests/examples before creating
files. Do not mechanically reproduce Next.js conventions.

### Reference-site inspection

When visual screenshot interpretation is unavailable, inspect the
reference website structurally:

-   Retrieve the relevant page with `wget` or `curl`.
-   Inspect HTML structure and linked stylesheets.
-   Inspect font declarations, layout widths, spacing, colors,
    responsive breakpoints, and component markup.
-   Inspect image URLs, alt text, and dimensions where useful.
-   Download only relevant assets; do not crawl an entire domain.
-   If browser automation or screenshot capture is available, use it as
    additional evidence.
-   A downloaded HTML/CSS snapshot is not proof of exact rendered
    appearance. State uncertainty honestly and do not claim
    pixel-perfect verification without visual inspection.
-   Do not copy the reference site's branding, text, or assets.

## 5. Architecture and dependency direction

Keep the architecture explicit and role-oriented. Prefer top-level role
directories over repeating `entity/`, `repository/`, and `valueobject/`
folders inside every feature directory.

Suggested organization:

``` text
cmd/
  server/                    # Composition root and process startup

internal/
  domain/
    entities/
    valueobjects/
    repositories/            # Contracts only
    errors/
  application/               # Backend use cases only
    identity/
    publishing/
    comments/
    media/
  infrastructure/
    persistence/
      postgres/
    security/
    markdown/
    media/
    session/

app/                         # GHP route/page tree, Next.js-like in concept
components/                  # Reusable page-level UI components
partials/                    # GHP fragments included with <go:require>
public/                      # Compiled CSS, JS, images, fonts
styles/                      # SCSS source
scripts/                     # Vanilla browser JavaScript
```

This is a guide, not a reason to create empty packages or dozens of
trivial files. Keep cohesive code together and split only when it
improves clarity.

Dependency rules:

-   Domain must not import GHP, HTTP presentation, PostgreSQL, or
    filesystem implementations.
-   Application services depend on domain types and repository
    contracts, not concrete database adapters.
-   Infrastructure implements external contracts.
-   `internal/application` contains backend use cases only. It must not
    contain GHP pages, templates, frontend components, or route files.
-   GHP route/page code under `app/` is the web presentation layer. It
    translates route input into application use-case calls and renders
    server-side pages.
-   GHP pages receive explicit page data/view models, never raw database
    records or password hashes.
-   `components/` contains reusable page-level UI components;
    `partials/` contains reusable GHP template fragments included with
    `<go:require>`.
-   `public/` contains served static assets, `styles/` contains SCSS
    source, and `scripts/` contains vanilla browser JavaScript.
-   Do not create a parallel `internal/presentation/web` tree unless
    GHP's verified integration genuinely requires a separate HTTP
    adapter. If one is required, keep it as a thin adapter and do not
    move GHP pages or templates into it.
-   Business invariants belong in domain entities and Value Objects, not
    handlers or SQL repositories.

Avoid circular dependencies and global mutable dependencies. Use
constructors for dependency injection.

## 6. Repository interfaces and database adapters

Repository contracts belong at the domain/application boundary.
Implementations belong in infrastructure.

Use idiomatic Go interface names:

-   `PostRepository`
-   `CommentRepository`
-   `TagRepository`
-   `UserRepository`

Do not append `Interface` to Go interface names. For example, prefer
`CommentRepository`, not `CommentRepositoriesInterface`.

Keep one interface focused on the persistence needs of its aggregate/use
cases. Do not create a generic CRUD repository using `any`, reflection,
or an oversized universal interface.

The PostgreSQL implementation belongs under
`infrastructure/persistence/postgres`. If MySQL support is added later,
implement the same contracts in a separate MySQL adapter. Application
services must not know which database adapter is active.

Database portability means:

-   Domain and application contracts do not expose vendor-specific
    types.
-   SQL dialect differences stay inside adapters.
-   Migrations are maintained per database dialect when necessary.
-   Transactions and vendor-specific error translation stay inside
    adapters.
-   Each adapter is tested against its actual database.

Do not promise that SQL or migrations are automatically portable between
PostgreSQL and MySQL.

## 7. DDD rules

-   Entities enforce their own invariants.
-   Value Objects validate at construction and remain immutable.
-   Value Objects compare by value.
-   Create Value Objects only when they provide meaningful semantics or
    validation.
-   Aggregate roots control consistency boundaries.
-   References between aggregates should generally use IDs, not entire
    aggregate objects.
-   Application services orchestrate use cases.
-   Repository contracts express actual required operations.
-   Do not introduce empty interfaces or abstractions solely to make the
    architecture look more elaborate.

Suggested concepts include `Post`, `Comment`, `Tag`, `User`, IDs,
`Username`, `PostTitle`, `PostSlug`, `MarkdownContent`, and
`PublicationStatus`. Adapt them to actual business rules.

## 8. Go code quality

-   Follow idiomatic Go and format with `gofmt`.
-   Keep functions and packages focused.
-   Handle errors explicitly.
-   Propagate `context.Context` through I/O operations.
-   Avoid panic for normal application errors.
-   Never silently discard errors.
-   Avoid unnecessary getters/setters and mutable shared state.
-   Use explicit constructors and dependencies.
-   Use structured logging.
-   Do not expose internal error details to visitors.
-   Keep exported APIs small and intentional.

## 9. Database and environment configuration

Application configuration describes application intent, not vendor
implementation.

-   Use `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASS`, and
    `DB_SSLMODE`.
-   Never make application code depend on `POSTGRES_*`.
-   Docker Compose translates `DB_*` values into the PostgreSQL image's
    required `POSTGRES_*` variables.
-   Use parameterized SQL.
-   Use migrations; do not rely on manual schema setup.
-   Enforce important invariants with database constraints as well as
    domain validation.
-   Use transactions for multi-record consistency.
-   Handle missing rows explicitly.
-   Never expose SQL errors to users.

Never commit `.env`, credentials, tokens, private keys, or other
secrets. Maintain `.env.example` with clearly identified
development-only values. Validate required production configuration at
startup. Never log passwords or secrets.

`ROOT_NAME` and `ROOT_PASS` initialize the first administrator only when
the account does not already exist. Initialization must be idempotent
and must not reset an existing account password on every restart.

## 10. Security

Security requirements are mandatory:

-   Hash passwords using Argon2id.
-   Rotate session identifiers after successful authentication.
-   Invalidate sessions on logout.
-   Protect all administrative routes with authorization middleware.
-   Use CSRF protection for state-changing requests.
-   Rate-limit login and public comment submission.
-   Use generic authentication failure messages.
-   Sanitize rendered Markdown HTML with an explicit allowlist policy.
-   Render comments as plain text.
-   Validate actual uploaded file content, not just extension or client
    MIME.
-   Generate safe, unique upload filenames.
-   Prevent path traversal and arbitrary filesystem writes.
-   Use parameterized SQL.
-   Configure secure cookie attributes correctly for the deployment
    environment.
-   Use appropriate security headers.
-   Require HTTPS in production.
-   Never rely on obscure URLs as access control.

Do not bypass security controls to make a test or demo easier.

## 11. Markdown and template safety

Markdown source is canonical. Render it with the selected Markdown
parser and sanitize generated HTML before passing it to a template.

Inspect GHP's actual escaping and trusted-HTML behavior. Never assume
ordinary interpolation is safe or that it renders HTML. Use only the
documented safe-rendering mechanism after sanitization.

Do not allow arbitrary scripts, event handlers, dangerous URL schemes,
or executable embeds.

Comments are plain text and must not be rendered as Markdown or trusted
HTML.

## 12. Frontend and design discipline

The editorial design system is specified in the root README. Follow it
consistently.

-   Centralize colors as semantic CSS custom properties.
-   Use the exact light and dark palette values in the README unless a
    reviewed design change is made.
-   Do not hardcode colors in individual components.
-   Use shared typography and spacing rules.
-   Use the specified editorial serif for headings, sans-serif for body,
    and monospace for code.
-   Keep article reading width near the specified target.
-   Maintain readable line length and generous paragraph spacing.
-   Support light and dark themes.
-   Respect system theme preference on first visit.
-   Persist manual theme selection.
-   Avoid theme flash during initialization.
-   Verify responsive behavior and prevent horizontal page overflow.
-   Use accessible focus states, labels, keyboard support, and touch
    targets.
-   Avoid arbitrary inline styles, random overrides, excessive shadows,
    gradients, and animations.
-   Do not use a frontend framework or SPA architecture.

A page is not complete merely because it renders. Check hierarchy,
typography, spacing, contrast, responsive behavior, and consistency with
existing components.

## 13. JavaScript

Use vanilla JavaScript for focused interactions only. GHP remains
responsible for server-rendered pages.

-   Do not create a client-side SPA.
-   Keep modules small and scoped.
-   Handle loading, success, and error states.
-   Use `fetch()` for asynchronous requests where appropriate.
-   Preserve essential navigation and reading without JavaScript.
-   Avoid adding dependencies for trivial browser behavior.

## 14. Dependencies

Before adding a dependency:

1.  Check whether the feature already exists in the project or standard
    library.
2.  Check maintenance status and release activity.
3.  Check compatibility with the project's Go version and GHP.
4.  Consider security, transitive dependencies, and complexity.
5.  Prefer established, focused libraries.

Do not add dependencies because they are fashionable or merely
convenient. Do not add a second library for a capability already covered
by an existing one.

## 15. Testing requirements

Every new business rule needs tests. Every repository behavior needs
tests. Every security-sensitive feature needs security tests.

-   Domain tests must run without PostgreSQL or Docker.
-   Application tests should use fakes where appropriate.
-   Infrastructure repositories and migrations need integration tests.
-   HTTP handlers, middleware, status codes, and template rendering need
    tests.
-   Test public visibility rules so drafts cannot leak.
-   Test Markdown and comment XSS.
-   Test upload validation and path traversal.
-   Test authentication, authorization, CSRF, rate limits, and session
    invalidation.

Do not weaken or delete tests merely to get a green build. Do not leave
known failing tests for a later issue. Never claim a check passed unless
it was actually executed.

Run relevant checks:

``` bash
gofmt -w .
go vet ./...
go test ./...
go test -race ./...
```

Also compile SCSS and run applicable frontend checks.

## 16. Documentation policy

Do not create additional documentation files or a documentation
directory.

Do not create `docs/`, `ARCHITECTURE.md`, `CONTRIBUTING.md`,
`DEVELOPMENT.md`, or redundant README files.

The explicitly required root `README.md` and this `AGENTS.md` are
exceptions.

Use code as documentation:

-   Clear names.
-   Explicit types.
-   Small functions.
-   Cohesive packages.
-   Tests that demonstrate behavior.
-   Comments only where they explain non-obvious decisions.

Update the root README when implementation facts change. The final
planned activity must inspect the finished project and turn the README
into a complete report of the actual architecture, domain, persistence,
GHP integration, security, operations, and tests.

## 17. Git, issues, and pull requests

-   Implement work incrementally through focused GitHub issues and PRs.
-   Read the issue and inspect existing code before editing.
-   Use a dedicated branch for each issue or focused task.
-   Reference the issue in the PR.
-   Include scope, implementation notes, and tests in the PR
    description.
-   Review the full diff before opening the PR.
-   Keep formatting-only changes separate from feature work when
    practical.
-   Do not merge with failing required checks.
-   Do not bypass branch protection.
-   Never force-push protected branches.
-   Never commit generated uploads, secrets, or temporary artifacts.

Use Conventional Commits in English, such as:

``` text
feat(publishing): add post publication workflow
fix(markdown): sanitize rendered HTML
test(comments): cover moderation transitions
refactor(persistence): isolate postgres repositories
```

When an agent contributed to a commit, include the applicable co-author
trailer:

``` text
Co-authored-by: opencode-agent[bot] <opencode-agent[bot]@users.noreply.github.com>
```

Do not fabricate contributors or add a co-author trailer when the agent
did not contribute.

## 18. Context compaction

After every completed issue/activity, compact working context before
starting the next one.

Preserve:

-   Completed work.
-   Architectural decisions and reasons.
-   Files created or modified.
-   Tests and checks actually executed, including results.
-   Unresolved problems and risks.
-   Current issue, branch, and PR state.
-   Next planned activity.

Do not repeat completed investigation or discard decisions needed by the
next activity. Context compaction is a work-continuity practice; it does
not mean deleting code, commits, issue history, or project records.

## 19. Definition of done

A task is done only when:

-   Its acceptance criteria are met.
-   Relevant tests have been added and run.
-   Relevant quality checks pass.
-   Security and accessibility implications have been considered.
-   No duplicate implementation was introduced.
-   The full diff has been reviewed.
-   Documentation/README is updated when implementation facts materially
    changed.
-   The PR is focused and references the correct issue.
-   Agent co-author attribution is present when applicable.

Do not mark an issue complete because the code merely compiles.
