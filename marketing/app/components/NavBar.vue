<template>
  <header class="nav-wrap">
    <div class="container nav-inner">
      <a href="#" class="brand">
        <span class="brand-mark" aria-hidden="true">
          <span class="px" />
          <span class="px px-light" />
          <span class="px px-light" />
          <span class="px" />
        </span>
        <span class="brand-text">HYAS</span>
        <span class="brand-tag">v1</span>
      </a>

      <nav class="nav-links" aria-label="Primary">
        <a href="#preview">Live Diff</a>
        <a href="#workflow">Workflow</a>
        <a href="#features">Features</a>
        <a href="#quickstart">Quickstart</a>
      </nav>

      <div class="nav-actions">
        <a
          href="https://github.com/icosillion/hyas"
          target="_blank"
          rel="noopener noreferrer"
          class="pop-btn pop-btn-white nav-gh"
        >
          GitHub ↗
        </a>
      </div>
    </div>
  </header>
</template>

<style scoped>
.nav-wrap {
  position: sticky;
  top: 0;
  z-index: 40;
  background: var(--hyas-white);
  border-bottom: var(--border-ink);
}

.nav-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  height: 70px;
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 0.6rem;
  text-decoration: none;
  color: var(--hyas-navy);
}

.brand-mark {
  display: grid;
  grid-template-columns: repeat(2, 10px);
  grid-template-rows: repeat(2, 10px);
  border: 2px solid var(--hyas-navy);
  box-shadow: 3px 3px 0 var(--hyas-navy);
}

.px {
  background: var(--hyas-navy);
}

.px-light {
  background: var(--hyas-sky);
}

.brand-text {
  font-family: var(--font-display);
  font-weight: 800;
  font-size: 1.4rem;
  letter-spacing: -0.02em;
}

.brand-tag {
  font-family: var(--font-mono);
  font-size: 0.7rem;
  font-weight: 700;
  background: var(--hyas-sky);
  border: 2px solid var(--hyas-navy);
  padding: 0.1rem 0.38rem;
}

.nav-links {
  display: flex;
  align-items: center;
  gap: 1.5rem;
}

.nav-links a {
  font-weight: 700;
  font-size: 0.92rem;
  text-decoration: none;
  color: var(--hyas-navy);
  padding: 0.25rem 0.4rem;
  border-bottom: 2px solid transparent;
  transition: border-color 0.12s ease, background-color 0.12s ease;
}

.nav-links a:hover {
  background: var(--hyas-ice);
  border-bottom-color: var(--hyas-navy);
}

.nav-gh {
  padding: 0.48rem 0.95rem;
  font-size: 0.85rem;
}

@media (max-width: 768px) {
  .nav-links {
    display: none;
  }
}
</style>
