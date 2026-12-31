<template>
  <section id="features" class="features-section">
    <div class="container">
      <div class="section-head">
        <span class="pop-badge">BUILT FOR POSTGRES</span>
        <h2 class="section-heading">Declarative power without migration sprawl</h2>
      </div>

      <div class="features-grid">
        <article v-for="feat in features" :key="feat.title" class="pop-card feat-card">
          <div class="feat-top">
            <span class="feat-icon" aria-hidden="true">{{ feat.glyph }}</span>
            <span class="feat-tag">{{ feat.tag }}</span>
          </div>
          <h3>{{ feat.title }}</h3>
          <p>{{ feat.desc }}</p>
        </article>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
const features = [
  {
    glyph: '◎',
    tag: 'INTROSPECTION',
    title: 'Live Database Introspection',
    desc: 'Automatically read your existing PostgreSQL catalog—tables, columns, defaults, indexes, and foreign keys—and export clean Starlark with hyas generate.'
  },
  {
    glyph: '⇄',
    tag: 'SMART DIFFING',
    title: 'Precision SQL Diffs',
    desc: 'Stop hand-writing numbered 001_up.sql files. Hyas compares your .star definitions against live Postgres state and emits minimal, ordered DDL.'
  },
  {
    glyph: '▣',
    tag: 'CROSS-PLATFORM',
    title: 'Single Static Binary',
    desc: 'Written in Go with zero runtime dependencies. Pre-built binaries ship for Linux and macOS across both amd64 and arm64 architectures.'
  },
  {
    glyph: '⚡',
    tag: 'CI/CD NATIVE',
    title: 'GitHub Actions Ready',
    desc: 'Configure once with HYAS_DSN and drop icosillion/hyas@v1 directly into your pull request and deployment workflows.'
  }
]
</script>

<style scoped>
.features-section {
  padding: 4.5rem 0;
  background: var(--hyas-sky);
  border-top: var(--border-ink);
}

.section-head {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.75rem;
  margin-bottom: 2.25rem;
}

.features-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 1.5rem;
}

.feat-card {
  padding: 1.6rem;
  background: var(--hyas-white);
  position: relative;
}

.feat-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 1rem;
}

.feat-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  font-size: 1.35rem;
  font-weight: 800;
  background: var(--hyas-sky);
  border: 2.5px solid var(--hyas-navy);
  box-shadow: 3px 3px 0 var(--hyas-navy);
}

.feat-tag {
  font-family: var(--font-mono);
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  padding: 0.22rem 0.55rem;
  background: var(--hyas-navy);
  color: var(--hyas-sky);
}

.feat-card h3 {
  font-family: var(--font-display);
  font-size: 1.35rem;
  font-weight: 800;
  margin: 0 0 0.55rem;
}

.feat-card p {
  margin: 0;
  font-size: 0.96rem;
  color: #163246;
}

@media (max-width: 768px) {
  .features-grid {
    grid-template-columns: 1fr;
  }
}
</style>
