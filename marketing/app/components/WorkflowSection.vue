<template>
  <section id="workflow" class="workflow-section halftone-ice">
    <div class="container">
      <div class="section-head">
        <span class="pop-badge">3-STEP LOOP</span>
        <h2 class="section-heading">How Hyas keeps schemas in sync</h2>
      </div>

      <div class="workflow-grid">
        <article v-for="step in steps" :key="step.num" class="pop-card step-card">
          <div class="step-header halftone-sky">
            <span class="step-num">{{ step.num }}</span>
            <span class="step-cmd">{{ step.cmd }}</span>
          </div>
          <div class="step-body">
            <h3>{{ step.title }}</h3>
            <p>{{ step.desc }}</p>
            <div class="step-snippet">
              <code>{{ step.snippet }}</code>
            </div>
          </div>
        </article>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
const steps = [
  {
    num: '01',
    cmd: '*.star',
    title: 'Define .star schema',
    desc: 'Describe tables, columns, primary keys, foreign keys, and indexes in clean Starlark files—or bootstrap from an existing database.',
    snippet: 'hyas generate --dir migrations/'
  },
  {
    num: '02',
    cmd: 'hyas plan',
    title: 'Inspect & diff',
    desc: 'Hyas inspects your live PostgreSQL instance via --dsn or HYAS_DSN and computes the exact DDL statements needed to match your code.',
    snippet: 'hyas plan -m migrations/'
  },
  {
    num: '03',
    cmd: 'hyas apply',
    title: 'Apply with confidence',
    desc: 'Execute the planned SQL migrations locally or in CI/CD so your database state always converges on your Starlark source of truth.',
    snippet: 'hyas apply -m migrations/'
  }
]
</script>

<style scoped>
.workflow-section {
  padding: 4.5rem 0;
}

.section-head {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.75rem;
  margin-bottom: 2.25rem;
}

.workflow-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 1.5rem;
}

.step-card {
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.step-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0.9rem 1.2rem;
  border-bottom: var(--border-ink);
}

.step-num {
  font-family: var(--font-display);
  font-size: 1.7rem;
  font-weight: 800;
  background: #ffffff;
  border: 2px solid var(--hyas-navy);
  padding: 0.1rem 0.55rem;
  box-shadow: 3px 3px 0 var(--hyas-navy);
}

.step-cmd {
  font-family: var(--font-mono);
  font-size: 0.82rem;
  font-weight: 700;
  background: var(--hyas-navy);
  color: var(--hyas-sky);
  padding: 0.3rem 0.65rem;
}

.step-body {
  padding: 1.35rem 1.25rem 1.5rem;
  display: flex;
  flex-direction: column;
  flex: 1;
}

.step-body h3 {
  font-family: var(--font-display);
  font-size: 1.35rem;
  font-weight: 800;
  margin: 0 0 0.6rem;
}

.step-body p {
  margin: 0 0 1.25rem;
  font-size: 0.96rem;
  color: #193549;
  flex: 1;
}

.step-snippet {
  background: var(--hyas-ink);
  color: var(--hyas-sky);
  font-family: var(--font-mono);
  font-size: 0.8rem;
  padding: 0.65rem 0.85rem;
  border: 2px solid var(--hyas-navy);
}

@media (max-width: 900px) {
  .workflow-grid {
    grid-template-columns: 1fr;
  }
}
</style>
