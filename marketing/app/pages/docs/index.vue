<template>
  <div class="docs-page">
    <section class="docs-hero halftone-sky">
      <div class="container docs-hero-inner">
        <div class="docs-breadcrumbs">
          <NuxtLink to="/">Home</NuxtLink>
          <span>/</span>
          <span>Documentation</span>
        </div>
        <span class="pop-badge">HYAS CLI DOCUMENTATION</span>
        <h1 class="docs-title">Declarative PostgreSQL migrations, documented.</h1>
        <p class="docs-subtitle">
          Everything you need to install Hyas, write your first <code>.star</code> schema, preview SQL diffs, and
          safely apply changes to PostgreSQL.
        </p>
        <div class="docs-hero-actions">
          <a href="#quickstart" class="pop-btn pop-btn-navy">Start Quickstart ↓</a>
          <NuxtLink to="/docs/github-actions" class="pop-btn pop-btn-white">
            GitHub Actions Tutorial →
          </NuxtLink>
        </div>
      </div>
    </section>

    <div class="dither-band-sky-to-white" aria-hidden="true" />

    <section class="docs-body halftone-ice">
      <div class="container docs-layout">
        <aside class="docs-sidebar" aria-label="Documentation sections">
          <div class="pop-card sidebar-card">
            <div class="sidebar-label">ON THIS PAGE</div>
            <nav class="sidebar-nav">
              <a href="#quickstart">Quickstart</a>
              <a href="#cli-features">CLI Features</a>
              <a href="#global-flags">Global Flags &amp; Env</a>
              <a href="#cmd-plan">hyas plan</a>
              <a href="#cmd-apply">hyas apply</a>
              <a href="#cmd-generate">hyas generate</a>
              <a href="#cmd-version">hyas version</a>
              <a href="#starlark-api">Starlark Schema API</a>
            </nav>

            <div class="sidebar-divider" />

            <div class="sidebar-label">GUIDES</div>
            <nav class="sidebar-nav">
              <NuxtLink to="/docs" class="is-active">CLI &amp; Quickstart</NuxtLink>
              <NuxtLink to="/docs/github-actions">GitHub Actions Setup →</NuxtLink>
            </nav>
          </div>
        </aside>

        <div class="docs-content">
          <!-- QUICKSTART -->
          <section id="quickstart" class="doc-section">
            <span class="pop-badge">01 / QUICKSTART</span>
            <h2 class="section-heading doc-heading">Up and running in 4 steps</h2>
            <p class="doc-lead">
              Hyas compares your desired schema written in Starlark (<code>.star</code> files) against a live
              PostgreSQL database and generates the exact SQL needed to converge them.
            </p>

            <div class="steps-grid">
              <article class="pop-card step-card">
                <div class="step-num">STEP 01</div>
                <h3>Install the CLI</h3>
                <p>
                  Download a pre-compiled binary for Linux or macOS (<code>amd64</code> / <code>arm64</code>) from
                  <a href="https://github.com/icosillion/hyas/releases" target="_blank" rel="noopener noreferrer">GitHub Releases</a>,
                  or build from source with Go 1.27.5+:
                </p>
                <pre class="code-block"><code>git clone https://github.com/icosillion/hyas
cd hyas
make build
# Binary is at bin/hyas</code></pre>
              </article>

              <article class="pop-card step-card">
                <div class="step-num">STEP 02</div>
                <h3>Configure your DSN</h3>
                <p>
                  Set <code>HYAS_DSN</code> in your environment or pass <code>--dsn</code> to any command.
                  <code>--dsn</code> always takes precedence if both are set.
                </p>
                <pre class="code-block"><code>export HYAS_DSN="postgres://user:password@localhost:5432/dbname?sslmode=disable"</code></pre>
              </article>

              <article class="pop-card step-card">
                <div class="step-num">STEP 03</div>
                <h3>Define or Generate Schema</h3>
                <p>
                  Bootstrap from an existing database with <code>hyas generate --dir migrations/</code>, or create a
                  <code>users.star</code> file in your working directory:
                </p>
                <pre class="code-block"><code>table(
    name = "users",
    schema = schema.public,
    columns = [
        column(name = "id", nullable = False, type = uuid, default = sql("uuid_generate_v7()")),
        column(name = "email", nullable = False, type = varchar(255)),
        column(name = "created_at", nullable = False, type = timestamp, default = sql("now()")),
    ],
    primary_key = primary_key(columns = [column.id]),
    indices = [
        index(name = "idx_users_email", columns = ["email"], unique = True),
    ],
)</code></pre>
              </article>

              <article class="pop-card step-card">
                <div class="step-num">STEP 04</div>
                <h3>Plan &amp; Apply</h3>
                <p>
                  Preview the computed diff and syntax-highlighted SQL, then apply it interactively (or pass
                  <code>--yes</code> in automation).
                </p>
                <pre class="code-block"><code># Preview changes without modifying the database
hyas plan

# Apply changes (prompts for confirmation; destructive drops require typing 'yes')
hyas apply</code></pre>
              </article>
            </div>
          </section>

          <!-- CLI FEATURES -->
          <section id="cli-features" class="doc-section">
            <span class="pop-badge">02 / CLI FEATURES</span>
            <h2 class="section-heading doc-heading">Built for local dev and CI/CD safety</h2>

            <div class="feature-list">
              <div class="pop-card mini-feat">
                <h3>Declarative Starlark Config</h3>
                <p>
                  Define tables, columns, constraints, indexes, views, functions, triggers, RLS policies, roles, and
                  grants in deterministic, Python-like <code>.star</code> files.
                </p>
              </div>
              <div class="pop-card mini-feat">
                <h3>Live Catalog Introspection</h3>
                <p>
                  Connects directly to PostgreSQL to read the live schema—no shadow database or local migration history
                  table required.
                </p>
              </div>
              <div class="pop-card mini-feat">
                <h3>Destructive Change Guardrails</h3>
                <p>
                  <code>hyas apply</code> highlights <code>+</code> creates, <code>~</code> alters, and
                  <code>-</code> drops, warns when drops are present, and refuses non-TTY runs without explicit
                  <code>--yes</code> / <code>--auto-approve</code>.
                </p>
              </div>
              <div class="pop-card mini-feat">
                <h3>Transactional &amp; Non-Transactional DDL</h3>
                <p>
                  Statements are split into transactional and non-transactional batches (such as concurrent operations)
                  and executed cleanly via <code>ExecStatements</code>.
                </p>
              </div>
            </div>
          </section>

          <!-- GLOBAL FLAGS -->
          <section id="global-flags" class="doc-section">
            <span class="pop-badge">03 / GLOBAL FLAGS</span>
            <h2 class="section-heading doc-heading">Persistent flags &amp; environment</h2>
            <p class="doc-lead">
              These flags are available on every <code>hyas</code> subcommand:
            </p>

            <div class="pop-card table-card">
              <table class="doc-table">
                <thead>
                  <tr>
                    <th>Flag / Env</th>
                    <th>Default</th>
                    <th>Description</th>
                  </tr>
                </thead>
                <tbody>
                  <tr>
                    <td><code>-m, --migrations-dir</code></td>
                    <td><code>.</code></td>
                    <td>Directory containing <code>*.star</code> migration files.</td>
                  </tr>
                  <tr>
                    <td><code>--dsn</code></td>
                    <td><code>""</code></td>
                    <td>PostgreSQL connection string. Overrides <code>HYAS_DSN</code> when both are set.</td>
                  </tr>
                  <tr>
                    <td><code>HYAS_DSN</code></td>
                    <td><code>""</code></td>
                    <td>Environment variable fallback for the PostgreSQL connection string.</td>
                  </tr>
                  <tr>
                    <td><code>--no-color</code></td>
                    <td><code>false</code></td>
                    <td>Disable ANSI colors and terminal styling—ideal for CI log output.</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>

          <!-- COMMANDS -->
          <section id="cmd-plan" class="doc-section">
            <span class="pop-badge">04 / COMMANDS</span>
            <h2 class="section-heading doc-heading">Command Reference</h2>

            <article class="pop-card cmd-card">
              <div class="cmd-header">
                <h3><code>hyas plan</code></h3>
                <span class="cmd-tag">READ-ONLY DIFF</span>
              </div>
              <p>
                Loads all <code>*.star</code> files in <code>--migrations-dir</code>, introspects the target database,
                and prints the detected changes (<code>+</code> create, <code>~</code> alter, <code>-</code> drop), a
                summary count, and the generated SQL. If neither <code>--dsn</code> nor <code>HYAS_DSN</code> is set
                in interactive mode, Hyas warns and compares against an empty database state.
              </p>
              <div class="flag-row">
                <code>--detailed-exitcode</code>
                <span>Return exit code <code>2</code> when changes are detected (<code>0</code> = no changes, <code>1</code> = error, <code>2</code> = changes).</span>
              </div>
              <pre class="code-block"><code># Plan from a custom directory and fail/branch in CI if drift exists
hyas plan -m migrations/ --detailed-exitcode --no-color</code></pre>
            </article>

            <article id="cmd-apply" class="pop-card cmd-card">
              <div class="cmd-header">
                <h3><code>hyas apply</code></h3>
                <span class="cmd-tag">EXECUTE MIGRATIONS</span>
              </div>
              <p>
                Computes the diff and displays the change list and summary. When destructive (<code>DROP</code>)
                changes are detected, Hyas prints a data-loss warning and requires typing <code>yes</code> to confirm;
                non-destructive plans prompt with <code>[y/N]</code>. In non-interactive environments (no TTY), Hyas
                refuses to apply unless <code>--yes</code> or <code>--auto-approve</code> is passed.
              </p>
              <div class="flag-row">
                <code>-y, --yes</code>
                <span>Skip the interactive confirmation prompt.</span>
              </div>
              <div class="flag-row">
                <code>--auto-approve</code>
                <span>Alias for <code>--yes</code> to skip interactive confirmation in CI/CD.</span>
              </div>
              <pre class="code-block"><code># Apply migrations non-interactively in CI
hyas apply -m migrations/ --auto-approve</code></pre>
            </article>

            <article id="cmd-generate" class="pop-card cmd-card">
              <div class="cmd-header">
                <h3><code>hyas generate</code></h3>
                <span class="cmd-tag">INTROSPECT DB</span>
              </div>
              <p>
                Connects to the database specified by <code>--dsn</code> or <code>HYAS_DSN</code> and exports its
                current schema as Starlark configuration. Without <code>--dir</code>, it prints the full schema to
                <code>stdout</code>. With <code>--dir</code>, it writes one <code>&lt;table&gt;.star</code> file per
                table plus <code>schema.star</code> for non-table objects (extensions, enums, views, functions, etc.),
                skipping existing files unless <code>--force</code> is set.
              </p>
              <div class="flag-row">
                <code>-d, --dir</code>
                <span>Directory to write generated <code>.star</code> files into.</span>
              </div>
              <div class="flag-row">
                <code>-f, --force</code> / <code>--overwrite</code>
                <span>Overwrite existing <code>.star</code> files instead of skipping them.</span>
              </div>
              <pre class="code-block"><code># Export an existing database into migrations/
hyas generate --dir migrations/ --force</code></pre>
            </article>

            <article id="cmd-version" class="pop-card cmd-card">
              <div class="cmd-header">
                <h3><code>hyas version</code></h3>
                <span class="cmd-tag">BUILD INFO</span>
              </div>
              <p>Prints the current Hyas binary version (e.g., <code>hyas v1.0.0</code> or <code>hyas dev</code>).</p>
              <pre class="code-block"><code>hyas version</code></pre>
            </article>
          </section>

          <!-- STARLARK API -->
          <section id="starlark-api" class="doc-section">
            <span class="pop-badge">05 / STARLARK API</span>
            <h2 class="section-heading doc-heading">Supported PostgreSQL objects &amp; builtins</h2>
            <p class="doc-lead">
              Hyas exposes a rich set of Starlark builtins so your schema files stay readable and type-safe. Reference
              columns via <code>column.id</code> and cross-table columns via <code>table.users.column.id</code>.
            </p>

            <div class="api-grid">
              <div class="pop-card api-group">
                <h3>Tables &amp; Constraints</h3>
                <div class="chip-wrap">
                  <code>table()</code>
                  <code>column()</code>
                  <code>primary_key()</code>
                  <code>foreign_key()</code>
                  <code>unique()</code>
                  <code>check()</code>
                  <code>exclude()</code>
                  <code>index()</code>
                  <code>partition_by()</code>
                  <code>partition_of()</code>
                </div>
              </div>

              <div class="pop-card api-group">
                <h3>Types, Schemas &amp; Extensions</h3>
                <div class="chip-wrap">
                  <code>schema.public</code>
                  <code>schema()</code>
                  <code>extension()</code>
                  <code>enum()</code>
                  <code>composite_type()</code>
                  <code>composite_attribute()</code>
                  <code>range_type()</code>
                  <code>domain()</code>
                  <code>sequence()</code>
                </div>
              </div>

              <div class="pop-card api-group">
                <h3>Views, Logic &amp; Security</h3>
                <div class="chip-wrap">
                  <code>view()</code>
                  <code>materialized_view()</code>
                  <code>function()</code>
                  <code>procedure()</code>
                  <code>arg()</code>
                  <code>trigger()</code>
                  <code>policy()</code>
                  <code>role()</code>
                  <code>grant()</code>
                  <code>default_privilege()</code>
                  <code>comment()</code>
                </div>
              </div>

              <div class="pop-card api-group">
                <h3>Column Types &amp; Helpers</h3>
                <div class="chip-wrap">
                  <code>uuid</code>
                  <code>timestamp</code>
                  <code>text</code>
                  <code>varchar(n)</code>
                  <code>char(n)</code>
                  <code>numeric(p, s)</code>
                  <code>decimal(p, s)</code>
                  <code>bit(n)</code>
                  <code>varbit(n)</code>
                  <code>array()</code>
                  <code>sql()</code>
                  <code>CASCADE</code>
                  <code>NO_ACTION</code>
                  <code>SET_NULL</code>
                  <code>RESTRICT</code>
                  <code>SET_DEFAULT</code>
                </div>
              </div>
            </div>
          </section>

          <!-- NEXT PAGE CALLOUT -->
          <section class="next-callout pop-card halftone-navy">
            <div>
              <span class="pop-badge">NEXT TUTORIAL</span>
              <h2>Automate migrations with GitHub Actions</h2>
              <p>
                Learn how to install <code>icosillion/hyas@v1</code> in your CI workflows, configure secrets, preview
                diffs on pull requests, and auto-apply on merge.
              </p>
            </div>
            <NuxtLink to="/docs/github-actions" class="pop-btn pop-btn-primary">
              Read GitHub Actions Tutorial →
            </NuxtLink>
          </section>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
useHead({
  title: 'Documentation — Hyas CLI',
  meta: [
    {
      name: 'description',
      content: 'Quickstart guide, CLI command reference, and Starlark schema API documentation for Hyas.'
    }
  ]
})
</script>

<style scoped>
.docs-hero {
  padding: 3.5rem 0 3.25rem;
}

.docs-hero.halftone-sky {
  background-image: radial-gradient(rgba(11, 29, 44, 0.14) 1.35px, transparent 1.35px);
}

.docs-hero-inner {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 1rem;
}

.docs-breadcrumbs {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  font-family: var(--font-mono);
  font-size: 0.8rem;
  font-weight: 700;
  background: var(--hyas-white);
  border: 2px solid var(--hyas-navy);
  padding: 0.25rem 0.6rem;
}

.docs-breadcrumbs a {
  color: var(--hyas-navy);
  text-decoration: none;
  border-bottom: 2px solid var(--hyas-sky);
}

.docs-title {
  font-family: var(--font-display);
  font-size: clamp(2.1rem, 4.5vw, 3.4rem);
  font-weight: 800;
  line-height: 1.05;
  letter-spacing: -0.025em;
  margin: 0;
  max-width: 18ch;
}

.docs-subtitle {
  margin: 0;
  max-width: 62ch;
  font-size: 1.08rem;
  font-weight: 500;
}

.docs-subtitle code {
  font-family: var(--font-mono);
  background: var(--hyas-white);
  border: 1.5px solid var(--hyas-navy);
  padding: 0.1rem 0.35rem;
}

.docs-hero-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.85rem;
  margin-top: 0.4rem;
}

.docs-body {
  padding: 3.5rem 0 5rem;
}

.docs-body.halftone-ice {
  background-image: radial-gradient(rgba(115, 195, 226, 0.25) 1.5px, transparent 1.5px);
}

.docs-layout {
  display: grid;
  grid-template-columns: 260px minmax(0, 1fr);
  gap: 2.25rem;
  align-items: start;
}

.docs-sidebar {
  position: sticky;
  top: 90px;
}

.sidebar-card {
  padding: 1.25rem;
}

.sidebar-label {
  font-family: var(--font-mono);
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--hyas-mid);
  margin-bottom: 0.6rem;
}

.sidebar-nav {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}

.sidebar-nav a {
  font-size: 0.9rem;
  font-weight: 700;
  color: var(--hyas-navy);
  text-decoration: none;
  padding: 0.32rem 0.5rem;
  border-left: 3px solid transparent;
  transition: background-color 0.12s ease, border-color 0.12s ease;
}

.sidebar-nav a:hover,
.sidebar-nav a.is-active {
  background: var(--hyas-ice);
  border-left-color: var(--hyas-navy);
}

.sidebar-divider {
  height: 2px;
  background: var(--hyas-navy);
  margin: 1.1rem 0;
}

.docs-content {
  display: flex;
  flex-direction: column;
  gap: 3.5rem;
}

.doc-section {
  scroll-margin-top: 90px;
}

.doc-heading {
  margin: 0.8rem 0 0.85rem;
}

.doc-lead {
  margin: 0 0 1.4rem;
  font-size: 1.02rem;
  color: #163246;
  max-width: 68ch;
}

.doc-lead code,
.step-card p code,
.mini-feat p code,
.cmd-card p code,
.doc-table code,
.flag-row code {
  font-family: var(--font-mono);
  font-size: 0.86em;
  font-weight: 700;
  background: var(--hyas-ice);
  border: 1.5px solid var(--hyas-navy);
  padding: 0.08rem 0.32rem;
}

.steps-grid {
  display: grid;
  grid-template-columns: 1fr;
  gap: 1.25rem;
}

.step-card {
  padding: 1.4rem;
}

.step-num {
  display: inline-block;
  font-family: var(--font-mono);
  font-size: 0.72rem;
  font-weight: 700;
  background: var(--hyas-navy);
  color: var(--hyas-sky);
  padding: 0.18rem 0.5rem;
  margin-bottom: 0.65rem;
}

.step-card h3,
.mini-feat h3,
.cmd-header h3,
.api-group h3 {
  font-family: var(--font-display);
  font-size: 1.25rem;
  font-weight: 800;
  margin: 0 0 0.5rem;
}

.step-card p {
  margin: 0 0 0.9rem;
  color: #163246;
}

.step-card p a {
  color: var(--hyas-navy);
  font-weight: 700;
  border-bottom: 2px solid var(--hyas-sky);
  text-decoration: none;
}

.code-block {
  margin: 0;
  padding: 1rem 1.15rem;
  background: var(--hyas-ink);
  color: #e9f7fd;
  border: 2.5px solid var(--hyas-navy);
  overflow-x: auto;
  font-family: var(--font-mono);
  font-size: 0.82rem;
  line-height: 1.58;
}

.feature-list {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 1.25rem;
}

.mini-feat {
  padding: 1.35rem;
}

.mini-feat p {
  margin: 0;
  color: #163246;
  font-size: 0.95rem;
}

.table-card {
  overflow-x: auto;
}

.doc-table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
  font-size: 0.94rem;
}

.doc-table th {
  font-family: var(--font-mono);
  font-size: 0.78rem;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  background: var(--hyas-sky);
  border-bottom: var(--border-ink);
  padding: 0.85rem 1rem;
}

.doc-table td {
  padding: 0.85rem 1rem;
  border-bottom: 2px solid var(--hyas-ice);
  vertical-align: top;
}

.doc-table tr:last-child td {
  border-bottom: none;
}

.cmd-card {
  padding: 1.45rem;
  margin-bottom: 1.25rem;
}

.cmd-card:last-child {
  margin-bottom: 0;
}

.cmd-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  margin-bottom: 0.65rem;
}

.cmd-header h3 {
  margin: 0;
}

.cmd-header h3 code {
  font-family: var(--font-mono);
  font-size: 1.15rem;
  background: var(--hyas-sky);
  border: 2px solid var(--hyas-navy);
  padding: 0.15rem 0.5rem;
}

.cmd-tag {
  font-family: var(--font-mono);
  font-size: 0.72rem;
  font-weight: 700;
  background: var(--hyas-navy);
  color: var(--hyas-sky);
  padding: 0.22rem 0.55rem;
}

.cmd-card p {
  margin: 0 0 1rem;
  color: #163246;
}

.flag-row {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.65rem;
  padding: 0.55rem 0.75rem;
  background: var(--hyas-white);
  border: 2px solid var(--hyas-navy);
  margin-bottom: 0.65rem;
  font-size: 0.92rem;
}

.cmd-card .code-block {
  margin-top: 0.9rem;
}

.api-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 1.25rem;
}

.api-group {
  padding: 1.35rem;
}

.chip-wrap {
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem;
  margin-top: 0.65rem;
}

.chip-wrap code {
  font-family: var(--font-mono);
  font-size: 0.78rem;
  font-weight: 700;
  background: var(--hyas-ice);
  border: 1.5px solid var(--hyas-navy);
  padding: 0.2rem 0.45rem;
}

.next-callout {
  padding: 2rem;
  background-color: var(--hyas-navy);
  background-image: radial-gradient(rgba(115, 195, 226, 0.14) 1.4px, transparent 1.4px);
  background-size: 10px 10px;
  color: var(--hyas-white);
  box-shadow: var(--shadow-pop-sky);
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 1.5rem;
}

.next-callout:hover {
  box-shadow: 8px 8px 0 var(--hyas-sky);
}

.next-callout h2 {
  font-family: var(--font-display);
  font-size: 1.65rem;
  font-weight: 800;
  margin: 0.75rem 0 0.45rem;
}

.next-callout p {
  margin: 0;
  color: var(--hyas-ice);
  max-width: 56ch;
}

.next-callout code {
  font-family: var(--font-mono);
  color: var(--hyas-sky);
}

@media (max-width: 960px) {
  .docs-layout {
    grid-template-columns: 1fr;
  }

  .docs-sidebar {
    position: static;
  }
}

@media (max-width: 720px) {
  .feature-list,
  .api-grid {
    grid-template-columns: 1fr;
  }
}
</style>
