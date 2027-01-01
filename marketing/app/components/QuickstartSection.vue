<template>
  <section id="quickstart" class="quickstart-section halftone-navy">
    <div class="container quickstart-grid">
      <div class="qs-intro">
        <span class="pop-badge">QUICKSTART & CI/CD</span>
        <h2 class="section-heading qs-heading">
          Ship your first declarative migration in 60 seconds.
        </h2>
        <p class="qs-copy">
          Install the binary locally, pass <code>--dsn</code> (or set <code>HYAS_DSN</code>), or drop the official
          <code>icosillion/hyas@v1</code> action into GitHub Actions.
        </p>

        <div class="qs-api-box pop-card">
          <div class="api-title">STARLARK API AT A GLANCE</div>
          <div class="api-chips">
            <code>table()</code>
            <code>column()</code>
            <code>primary_key()</code>
            <code>foreign_key()</code>
            <code>index()</code>
            <code>sql()</code>
            <code>schema.public</code>
            <code>CASCADE</code>
          </div>
        </div>

        <div class="qs-doc-actions">
          <NuxtLink to="/docs" class="pop-btn pop-btn-primary">
            Read CLI Docs →
          </NuxtLink>
          <NuxtLink to="/docs/github-actions" class="pop-btn pop-btn-white">
            GitHub Actions Guide →
          </NuxtLink>
        </div>
      </div>

      <div class="qs-terminal pop-card">
        <div class="qs-tabs" role="tablist" aria-label="Installation methods">
          <button
            v-for="(tab, idx) in tabs"
            :key="tab.id"
            type="button"
            role="tab"
            :aria-selected="activeTab === idx"
            :class="['qs-tab', { active: activeTab === idx }]"
            @click="activeTab = idx"
          >
            {{ tab.label }}
          </button>

          <button type="button" class="copy-btn" @click="copyCode">
            {{ copied ? 'Copied ✓' : 'Copy' }}
          </button>
        </div>

        <pre class="qs-code"><code>{{ tabs[activeTab].code }}</code></pre>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const tabs = [
  {
    id: 'gha',
    label: 'GitHub Action',
    code: `# .github/workflows/migrate.yml
- name: Install Hyas
  uses: icosillion/hyas@v1
  with:
    version: 'latest'

- name: Plan & Apply Schema
  env:
    HYAS_DSN: \${{ secrets.DATABASE_URL }}
  run: |
    hyas plan
    hyas apply`
  },
  {
    id: 'cli',
    label: 'CLI Quickstart',
    code: `# 1. Point Hyas at your PostgreSQL database (or pass --dsn to any command)
export HYAS_DSN="postgres://user:password@localhost:5432/dbname?sslmode=disable"

# 2. (Optional) Generate .star files from an existing DB
hyas generate --dir migrations/

# 3. Preview SQL diff, then apply
hyas plan
hyas apply`
  },
  {
    id: 'source',
    label: 'Build from Source',
    code: `# Requires Go 1.27.5+
git clone https://github.com/icosillion/hyas
cd hyas
make build

# Binary is ready at bin/hyas
./bin/hyas --help`
  }
]

const activeTab = ref(0)
const copied = ref(false)

async function copyCode() {
  try {
    await navigator.clipboard.writeText(tabs[activeTab.value].code)
    copied.value = true
    setTimeout(() => {
      copied.value = false
    }, 1800)
  } catch {
    copied.value = false
  }
}
</script>

<style scoped>
.quickstart-section {
  padding: 4.5rem 0;
  color: var(--hyas-white);
}

.quickstart-grid {
  display: grid;
  grid-template-columns: 0.95fr 1.15fr;
  gap: 2rem;
  align-items: start;
}

.qs-heading {
  color: var(--hyas-white);
  margin: 0.85rem 0 1rem;
}

.qs-copy {
  font-size: 1rem;
  color: var(--hyas-ice);
  margin: 0 0 1.5rem;
}

.qs-copy code {
  font-family: var(--font-mono);
  background: rgba(115, 195, 226, 0.18);
  color: var(--hyas-sky);
  padding: 0.12rem 0.35rem;
  border: 1px solid rgba(115, 195, 226, 0.4);
}

.qs-api-box {
  background: var(--hyas-white);
  color: var(--hyas-navy);
  padding: 1.1rem 1.2rem;
  box-shadow: var(--shadow-pop-sky);
}

.qs-api-box:hover {
  box-shadow: 8px 8px 0 var(--hyas-sky);
}

.api-title {
  font-family: var(--font-mono);
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  margin-bottom: 0.7rem;
}

.api-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem;
}

.api-chips code {
  font-family: var(--font-mono);
  font-size: 0.76rem;
  font-weight: 700;
  background: var(--hyas-ice);
  border: 1.5px solid var(--hyas-navy);
  padding: 0.2rem 0.48rem;
}

.qs-doc-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  margin-top: 1.25rem;
}

.qs-terminal {
  background: var(--hyas-ink);
  box-shadow: var(--shadow-pop-sky);
  overflow: hidden;
}

.qs-terminal:hover {
  box-shadow: 8px 8px 0 var(--hyas-sky);
}

.qs-tabs {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.4rem;
  padding: 0.75rem 1rem;
  background: var(--hyas-sky);
  border-bottom: var(--border-ink);
}

.qs-tab,
.copy-btn {
  font-family: var(--font-mono);
  font-size: 0.76rem;
  font-weight: 700;
  padding: 0.36rem 0.68rem;
  border: 2px solid var(--hyas-navy);
  background: #ffffff;
  color: var(--hyas-navy);
  cursor: pointer;
}

.qs-tab.active {
  background: var(--hyas-navy);
  color: var(--hyas-sky);
}

.copy-btn {
  margin-left: auto;
  background: var(--hyas-ice);
}

.copy-btn:hover {
  background: #ffffff;
}

.qs-code {
  margin: 0;
  padding: 1.35rem 1.25rem;
  overflow-x: auto;
  font-family: var(--font-mono);
  font-size: 0.82rem;
  line-height: 1.6;
  color: #e9f7fd;
}

@media (max-width: 900px) {
  .quickstart-grid {
    grid-template-columns: 1fr;
  }
}
</style>
