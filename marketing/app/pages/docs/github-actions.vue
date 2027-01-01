<template>
  <div class="docs-page">
    <section class="docs-hero halftone-sky">
      <div class="container docs-hero-inner">
        <div class="docs-breadcrumbs">
          <NuxtLink to="/">Home</NuxtLink>
          <span>/</span>
          <NuxtLink to="/docs">Documentation</NuxtLink>
          <span>/</span>
          <span>GitHub Actions</span>
        </div>
        <span class="pop-badge">CI/CD TUTORIAL</span>
        <h1 class="docs-title">Set up Hyas with GitHub Actions</h1>
        <p class="docs-subtitle">
          Install <code>icosillion/hyas@v1</code> on your runners, preview schema diffs on pull requests, and
          automatically apply PostgreSQL migrations on merge.
        </p>
        <div class="docs-hero-actions">
          <NuxtLink to="/docs" class="pop-btn pop-btn-white">← Back to CLI Docs</NuxtLink>
          <a href="#workflow-apply" class="pop-btn pop-btn-navy">Jump to Full Workflow ↓</a>
        </div>
      </div>
    </section>

    <div class="dither-band-sky-to-white" aria-hidden="true" />

    <section class="docs-body halftone-ice">
      <div class="container docs-layout">
        <aside class="docs-sidebar" aria-label="Tutorial sections">
          <div class="pop-card sidebar-card">
            <div class="sidebar-label">TUTORIAL STEPS</div>
            <nav class="sidebar-nav">
              <a href="#action-inputs">1. Action Inputs</a>
              <a href="#secrets">2. Database Secret</a>
              <a href="#workflow-plan">3. PR Plan Workflow</a>
              <a href="#workflow-apply">4. Auto-Apply Workflow</a>
              <a href="#ci-tips">5. CI Best Practices</a>
            </nav>

            <div class="sidebar-divider" />

            <div class="sidebar-label">GUIDES</div>
            <nav class="sidebar-nav">
              <NuxtLink to="/docs">CLI &amp; Quickstart</NuxtLink>
              <NuxtLink to="/docs/github-actions" class="is-active">GitHub Actions Setup</NuxtLink>
            </nav>
          </div>
        </aside>

        <div class="docs-content">
          <!-- STEP 1: ACTION INPUTS -->
          <section id="action-inputs" class="doc-section">
            <span class="pop-badge">STEP 01 / ACTION SETUP</span>
            <h2 class="section-heading doc-heading">The official <code>icosillion/hyas@v1</code> action</h2>
            <p class="doc-lead">
              The official composite action detects your runner's OS and architecture (Linux or macOS,
              <code>amd64</code> or <code>arm64</code>), downloads the release binary to
              <code>$HOME/.hyas/bin</code>, and adds <code>hyas</code> to <code>$GITHUB_PATH</code>.
            </p>

            <div class="pop-card table-card">
              <table class="doc-table">
                <thead>
                  <tr>
                    <th>Input</th>
                    <th>Required</th>
                    <th>Default</th>
                    <th>Description</th>
                  </tr>
                </thead>
                <tbody>
                  <tr>
                    <td><code>version</code></td>
                    <td>No</td>
                    <td><code>latest</code></td>
                    <td>Release tag to install (for example, <code>latest</code> or <code>v1.0.0</code>).</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>

          <!-- STEP 2: SECRETS -->
          <section id="secrets" class="doc-section">
            <span class="pop-badge">STEP 02 / CREDENTIALS</span>
            <h2 class="section-heading doc-heading">Add your database DSN as a GitHub Secret</h2>
            <p class="doc-lead">
              Never commit database credentials in workflow files. Store your PostgreSQL connection string in
              <strong>Settings &gt; Secrets and variables &gt; Actions</strong> as <code>DATABASE_URL</code> (or one
              secret per environment, such as <code>STAGING_DATABASE_URL</code> and <code>PROD_DATABASE_URL</code>).
            </p>

            <div class="pop-card info-card">
              <h3>Connection string format</h3>
              <p>
                Pass the secret to <code>HYAS_DSN</code> in your workflow step's <code>env</code> block:
              </p>
              <pre class="code-block"><code>postgres://hyas_migrator:super-secret@db.example.com:5432/app_prod?sslmode=require</code></pre>
            </div>
          </section>

          <!-- STEP 3: PR PLAN WORKFLOW -->
          <section id="workflow-plan" class="doc-section">
            <span class="pop-badge">STEP 03 / PULL REQUESTS</span>
            <h2 class="section-heading doc-heading">Preview schema diffs on every Pull Request</h2>
            <p class="doc-lead">
              Use <code>hyas plan</code> on pull requests to inspect the generated SQL before merging. Add
              <code>--no-color</code> for clean CI logs, and optionally <code>--detailed-exitcode</code> if you want to
              detect whether changes are pending (<code>0</code> = no changes, <code>1</code> = error, <code>2</code> =
              changes detected).
            </p>

            <div class="pop-card code-card">
              <div class="code-card-head">
                <span>.github/workflows/hyas-plan.yml</span>
                <button type="button" class="copy-btn" @click="copySnippet('plan', planWorkflow)">
                  {{ copiedId === 'plan' ? 'Copied ✓' : 'Copy YAML' }}
                </button>
              </div>
              <pre class="code-block"><code>{{ planWorkflow }}</code></pre>
            </div>
          </section>

          <!-- STEP 4: AUTO-APPLY WORKFLOW -->
          <section id="workflow-apply" class="doc-section">
            <span class="pop-badge">STEP 04 / DEPLOY ON MERGE</span>
            <h2 class="section-heading doc-heading">Apply migrations automatically on <code>main</code></h2>
            <p class="doc-lead">
              Because GitHub Actions runners have no interactive TTY, <code>hyas apply</code> requires either
              <code>--auto-approve</code> or <code>--yes</code>. Pair it with a GitHub Environment (such as
              <code>production</code>) if you want manual reviewer approval before the job runs.
            </p>

            <div class="pop-card code-card">
              <div class="code-card-head">
                <span>.github/workflows/hyas-apply.yml</span>
                <button type="button" class="copy-btn" @click="copySnippet('apply', applyWorkflow)">
                  {{ copiedId === 'apply' ? 'Copied ✓' : 'Copy YAML' }}
                </button>
              </div>
              <pre class="code-block"><code>{{ applyWorkflow }}</code></pre>
            </div>
          </section>

          <!-- STEP 5: BEST PRACTICES -->
          <section id="ci-tips" class="doc-section">
            <span class="pop-badge">STEP 05 / BEST PRACTICES</span>
            <h2 class="section-heading doc-heading">Production CI/CD checklist</h2>

            <div class="tips-grid">
              <div class="pop-card info-card">
                <h3>Pin your CLI version</h3>
                <p>
                  Set <code>version: 'v1.x.x'</code> in production workflows instead of <code>latest</code> so
                  deployments stay reproducible across runs.
                </p>
              </div>
              <div class="pop-card info-card">
                <h3>Point to your migrations directory</h3>
                <p>
                  If your <code>.star</code> files live in a subfolder like <code>migrations/</code>, pass
                  <code>-m migrations/</code> to both <code>hyas plan</code> and <code>hyas apply</code>.
                </p>
              </div>
              <div class="pop-card info-card">
                <h3>Guard destructive drops</h3>
                <p>
                  Run <code>hyas plan</code> in PR checks first so reviewers see any <code>- DROP</code> operations
                  before <code>hyas apply --auto-approve</code> executes on merge.
                </p>
              </div>
              <div class="pop-card info-card">
                <h3>Use concurrency groups</h3>
                <p>
                  Add a GitHub Actions <code>concurrency</code> key per environment so two merges never race to apply
                  DDL against the same database simultaneously.
                </p>
              </div>
            </div>
          </section>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

useHead({
  title: 'GitHub Actions Tutorial — Hyas',
  meta: [
    {
      name: 'description',
      content: 'Step-by-step tutorial for setting up Hyas declarative PostgreSQL migrations in GitHub Actions.'
    }
  ]
})

const planWorkflow = `name: Hyas Plan

on:
  pull_request:
    paths:
      - 'migrations/**'

jobs:
  plan:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Install Hyas
        uses: icosillion/hyas@v1
        with:
          version: 'latest'

      - name: Preview schema diff
        env:
          HYAS_DSN: \${{ secrets.DATABASE_URL }}
        run: |
          hyas plan -m migrations/ --no-color`

const applyWorkflow = `name: Hyas Apply

on:
  push:
    branches:
      - main
    paths:
      - 'migrations/**'

concurrency:
  group: hyas-production-migrate
  cancel-in-progress: false

jobs:
  migrate:
    runs-on: ubuntu-latest
    environment: production
    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Install Hyas
        uses: icosillion/hyas@v1
        with:
          version: 'latest'

      - name: Apply schema changes
        env:
          HYAS_DSN: \${{ secrets.DATABASE_URL }}
        run: |
          hyas apply -m migrations/ --auto-approve --no-color`

const copiedId = ref<string | null>(null)

async function copySnippet(id: string, text: string) {
  try {
    await navigator.clipboard.writeText(text)
    copiedId.value = id
    setTimeout(() => {
      if (copiedId.value === id) copiedId.value = null
    }, 1800)
  } catch {
    copiedId.value = null
  }
}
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

.doc-heading code {
  font-family: var(--font-mono);
  font-size: 0.85em;
  background: var(--hyas-sky);
  border: 2px solid var(--hyas-navy);
  padding: 0.05rem 0.4rem;
}

.doc-lead {
  margin: 0 0 1.4rem;
  font-size: 1.02rem;
  color: #163246;
  max-width: 68ch;
}

.doc-lead code,
.info-card p code,
.doc-table code {
  font-family: var(--font-mono);
  font-size: 0.86em;
  font-weight: 700;
  background: var(--hyas-ice);
  border: 1.5px solid var(--hyas-navy);
  padding: 0.08rem 0.32rem;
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

.tips-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 1.25rem;
}

.info-card {
  padding: 1.4rem;
}

.info-card h3 {
  font-family: var(--font-display);
  font-size: 1.22rem;
  font-weight: 800;
  margin: 0 0 0.5rem;
}

.info-card p {
  margin: 0 0 0.85rem;
  color: #163246;
  font-size: 0.95rem;
}

.info-card p:last-child {
  margin-bottom: 0;
}

.mini-tag {
  display: inline-block;
  font-family: var(--font-mono);
  font-size: 0.7rem;
  font-weight: 700;
  background: var(--hyas-navy);
  color: var(--hyas-sky);
  padding: 0.18rem 0.5rem;
  margin-bottom: 0.65rem;
}

.code-card {
  overflow: hidden;
  background: var(--hyas-ink);
}

.code-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.75rem 1rem;
  background: var(--hyas-sky);
  border-bottom: var(--border-ink);
  font-family: var(--font-mono);
  font-size: 0.8rem;
  font-weight: 700;
}

.copy-btn {
  font-family: var(--font-mono);
  font-size: 0.76rem;
  font-weight: 700;
  padding: 0.34rem 0.68rem;
  border: 2px solid var(--hyas-navy);
  background: var(--hyas-ice);
  color: var(--hyas-navy);
  cursor: pointer;
}

.copy-btn:hover {
  background: #ffffff;
}

.code-block {
  margin: 0;
  padding: 1.15rem 1.25rem;
  background: var(--hyas-ink);
  color: #e9f7fd;
  overflow-x: auto;
  font-family: var(--font-mono);
  font-size: 0.82rem;
  line-height: 1.58;
}

.info-card .code-block {
  border: 2px solid var(--hyas-navy);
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
  .tips-grid {
    grid-template-columns: 1fr;
  }
}
</style>
