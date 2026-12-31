<template>
  <section class="hero-section">
    <DitherBackdrop />

    <div class="container hero-grid">
      <div class="hero-copy pop-card">
        <div class="hero-badges">
          <span class="pop-badge">POSTGRESQL + STARLARK</span>
          <span class="pop-badge badge-sky">ZERO DRIFT</span>
        </div>

        <h1 class="hero-title">
          Ditch manual<br />
          <span class="highlight-sky">SQL scripts.</span>
        </h1>

        <p class="hero-tagline">
          Postgres schemas as code—introspect, diff, apply.
        </p>

        <p class="hero-sub">
          Define your tables, columns, indexes, and foreign keys declaratively in
          <strong>Starlark</strong>. Hyas introspects your live database and generates the exact SQL to converge state.
        </p>

        <div class="hero-ctas">
          <a href="#quickstart" class="pop-btn pop-btn-primary">
            Quickstart CLI ↓
          </a>
          <a href="#preview" class="pop-btn pop-btn-white">
            Inspect Live Diff
          </a>
        </div>
      </div>

      <div id="preview" class="diff-workbench pop-card">
        <div class="workbench-topbar">
          <div class="preset-tabs" role="tablist" aria-label="Schema examples">
            <button
              v-for="(item, idx) in presets"
              :key="item.id"
              type="button"
              role="tab"
              :aria-selected="activeIdx === idx"
              :class="['tab-btn', { active: activeIdx === idx }]"
              @click="selectPreset(idx)"
            >
              {{ item.filename }}
            </button>
          </div>

          <div class="mode-switch">
            <button
              type="button"
              :class="['mode-btn', { active: mode === 'plan' }]"
              @click="mode = 'plan'"
            >
              hyas plan
            </button>
            <button
              type="button"
              :class="['mode-btn', { active: mode === 'apply' }]"
              @click="mode = 'apply'"
            >
              hyas apply
            </button>
          </div>
        </div>

        <div class="workbench-panes">
          <div class="pane pane-star">
            <div class="pane-label">
              <span>INPUT // STARLARK</span>
              <span class="pill-mini">{{ activePreset.label }}</span>
            </div>
            <pre><code>{{ activePreset.starlark }}</code></pre>
          </div>

          <div class="pane pane-sql">
            <div class="pane-label">
              <span>{{ mode === 'plan' ? 'DIFF // HYAS PLAN' : 'EXECUTED // HYAS APPLY' }}</span>
              <span :class="['pill-mini', mode === 'apply' ? 'pill-applied' : 'pill-plan']">
                {{ mode === 'plan' ? activePreset.planBadge : 'APPLIED ✓' }}
              </span>
            </div>
            <pre><code>{{ mode === 'plan' ? activePreset.planOutput : activePreset.applyOutput }}</code></pre>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'

interface Preset {
  id: string
  filename: string
  label: string
  planBadge: string
  starlark: string
  planOutput: string
  applyOutput: string
}

const presets: Preset[] = [
  {
    id: 'users',
    filename: 'users.star',
    label: 'New Table',
    planBadge: '+1 TABLE, +1 INDEX',
    starlark: `table(
    name = "users",
    schema = schema.public,
    columns = [
        column(
            name = "id",
            nullable = False,
            default = sql("uuid_generate_v7()"),
            type = uuid,
        ),
        column(
            name = "email",
            nullable = False,
            type = varchar(255),
        ),
        column(
            name = "created_at",
            nullable = False,
            type = timestamp,
            default = sql("now()"),
        ),
    ],
    primary_key = primary_key(
        columns = [column.id],
    ),
    indices = [
        index(
            name = "idx_users_email",
            columns = ["email"],
            unique = True,
        ),
    ],
)`,
    planOutput: `$ hyas plan
Introspecting postgres://...@localhost:5432/app...
Diff computed against migrations/users.star:

+ CREATE TABLE "public"."users" (
+   "id" uuid NOT NULL DEFAULT uuid_generate_v7(),
+   "email" varchar(255) NOT NULL,
+   "created_at" timestamp NOT NULL DEFAULT now(),
+   CONSTRAINT "users_pkey" PRIMARY KEY ("id")
+ );
+ CREATE UNIQUE INDEX "idx_users_email"
+   ON "public"."users" ("email");

Plan: 2 statements to execute.`,
    applyOutput: `$ hyas apply
Introspecting postgres://...@localhost:5432/app...
Executing 2 statements in transaction...

✓ CREATE TABLE "public"."users" (14ms)
✓ CREATE UNIQUE INDEX "idx_users_email" (6ms)

Database state is now in sync with Starlark schema.`
  },
  {
    id: 'orders',
    filename: 'orders.star',
    label: 'Foreign Key',
    planBadge: '+1 TABLE, +1 FK',
    starlark: `table(
    name = "orders",
    schema = schema.public,
    columns = [
        column(name = "id", nullable = False, type = uuid),
        column(name = "user_id", nullable = False, type = uuid),
        column(name = "notes", nullable = True, type = text),
    ],
    primary_key = primary_key(columns = [column.id]),
    foreign_keys = [
        foreign_key(
            name = "fk_orders_user",
            columns = [column.user_id],
            ref_columns = [table.users.column.id],
            on_delete = CASCADE,
            on_update = NO_ACTION,
        ),
    ],
)`,
    planOutput: `$ hyas plan
Introspecting postgres://...@localhost:5432/app...
Diff computed against migrations/orders.star:

+ CREATE TABLE "public"."orders" (
+   "id" uuid NOT NULL,
+   "user_id" uuid NOT NULL,
+   "notes" text,
+   CONSTRAINT "orders_pkey" PRIMARY KEY ("id"),
+   CONSTRAINT "fk_orders_user" FOREIGN KEY ("user_id")
+     REFERENCES "public"."users" ("id")
+     ON DELETE CASCADE ON UPDATE NO ACTION
+ );

Plan: 1 statement to execute.`,
    applyOutput: `$ hyas apply
Introspecting postgres://...@localhost:5432/app...
Executing 1 statement in transaction...

✓ CREATE TABLE "public"."orders" (11ms)

Database state is now in sync with Starlark schema.`
  },
  {
    id: 'alter',
    filename: 'alter_users.star',
    label: 'Schema Diff',
    planBadge: '~1 COLUMN, +1 INDEX',
    starlark: `# Added "role" column + index to users.star
table(
    name = "users",
    schema = schema.public,
    columns = [
        column(name = "id", nullable = False, type = uuid),
        column(name = "email", nullable = False, type = varchar(255)),
        column(name = "role", nullable = False, type = varchar(64), default = sql("'member'")),
    ],
    primary_key = primary_key(columns = [column.id]),
    indices = [
        index(name = "idx_users_email", columns = ["email"], unique = True),
        index(name = "idx_users_role", columns = ["role"], unique = False),
    ],
)`,
    planOutput: `$ hyas plan
Introspecting postgres://...@localhost:5432/app...
Comparing live "public"."users" with users.star:

~ ALTER TABLE "public"."users"
~   ADD COLUMN "role" varchar(64) NOT NULL DEFAULT 'member';
+ CREATE INDEX "idx_users_role"
+   ON "public"."users" ("role");

Plan: 2 statements to execute.`,
    applyOutput: `$ hyas apply
Introspecting postgres://...@localhost:5432/app...
Executing 2 statements in transaction...

✓ ALTER TABLE "public"."users" ADD COLUMN "role" (9ms)
✓ CREATE INDEX "idx_users_role" (5ms)

Database state is now in sync with Starlark schema.`
  }
]

const activeIdx = ref(0)
const mode = ref<'plan' | 'apply'>('plan')

const activePreset = computed(() => presets[activeIdx.value])

function selectPreset(idx: number) {
  activeIdx.value = idx
}
</script>

<style scoped>
.hero-section {
  position: relative;
  overflow: hidden;
  padding: 3.5rem 0 4.25rem;
  background-color: var(--hyas-sky);
}

.hero-grid {
  position: relative;
  z-index: 2;
  display: grid;
  grid-template-columns: 0.92fr 1.18fr;
  gap: 2rem;
  align-items: start;
}

.hero-copy {
  padding: 2rem;
  background: var(--hyas-white);
}

.hero-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
  margin-bottom: 1.25rem;
}

.badge-sky {
  background: var(--hyas-sky);
  transform: rotate(-1.5deg);
}

.hero-title {
  font-family: var(--font-display);
  font-size: clamp(2.4rem, 4.4vw, 3.6rem);
  font-weight: 800;
  line-height: 1.02;
  letter-spacing: -0.03em;
  margin: 0 0 1rem;
}

.highlight-sky {
  display: inline-block;
  background: var(--hyas-sky);
  padding: 0 0.35rem;
  border: 2px solid var(--hyas-navy);
  box-shadow: 4px 4px 0 var(--hyas-navy);
  margin-top: 0.25rem;
}

.hero-tagline {
  font-family: var(--font-mono);
  font-size: 1rem;
  font-weight: 700;
  color: var(--hyas-navy);
  background: var(--hyas-ice);
  border-left: 4px solid var(--hyas-navy);
  padding: 0.65rem 0.85rem;
  margin: 0 0 1rem;
}

.hero-sub {
  font-size: 1.02rem;
  color: var(--hyas-navy);
  margin: 0 0 1.65rem;
}

.hero-ctas {
  display: flex;
  flex-wrap: wrap;
  gap: 0.85rem;
}

/* Workbench */
.diff-workbench {
  background: var(--hyas-navy);
  color: var(--hyas-white);
  overflow: hidden;
}

.workbench-topbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.75rem 1rem;
  background: var(--hyas-ice);
  border-bottom: var(--border-ink);
}

.preset-tabs,
.mode-switch {
  display: flex;
  gap: 0.4rem;
  flex-wrap: wrap;
}

.tab-btn,
.mode-btn {
  font-family: var(--font-mono);
  font-size: 0.76rem;
  font-weight: 700;
  padding: 0.38rem 0.68rem;
  border: 2px solid var(--hyas-navy);
  background: #ffffff;
  color: var(--hyas-navy);
  cursor: pointer;
  transition: background-color 0.12s ease, transform 0.12s ease;
}

.tab-btn.active {
  background: var(--hyas-sky);
  box-shadow: 2px 2px 0 var(--hyas-navy);
}

.mode-btn.active {
  background: var(--hyas-navy);
  color: var(--hyas-sky);
}

.workbench-panes {
  display: grid;
  grid-template-columns: 1fr 1fr;
}

.pane {
  padding: 1rem;
  min-width: 0;
}

.pane-star {
  background: #0f273a;
  border-right: 2px solid rgba(115, 195, 226, 0.25);
}

.pane-sql {
  background: var(--hyas-ink);
}

.pane-label {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  font-family: var(--font-mono);
  font-size: 0.7rem;
  font-weight: 700;
  letter-spacing: 0.06em;
  color: var(--hyas-sky);
  margin-bottom: 0.75rem;
}

.pill-mini {
  padding: 0.15rem 0.45rem;
  border: 1.5px solid var(--hyas-sky);
  font-size: 0.66rem;
  color: var(--hyas-white);
}

.pill-plan {
  background: rgba(115, 195, 226, 0.18);
}

.pill-applied {
  background: var(--hyas-sky);
  color: var(--hyas-navy);
}

pre {
  margin: 0;
  overflow-x: auto;
  font-family: var(--font-mono);
  font-size: 0.76rem;
  line-height: 1.5;
  color: #e6f5fc;
}

@media (max-width: 980px) {
  .hero-grid {
    grid-template-columns: 1fr;
  }

  .workbench-panes {
    grid-template-columns: 1fr;
  }

  .pane-star {
    border-right: none;
    border-bottom: 2px solid rgba(115, 195, 226, 0.25);
  }
}
</style>
