<template>
  <main class="tutorial-page">
    <header class="tutorial-header">
      <h1>{{ t("octo.tutorial.title") }}</h1>
      <p>{{ t("octo.tutorial.intro") }}</p>
    </header>

    <ol class="tutorial-steps">
      <li v-for="(step, index) in steps" :key="step.title" class="tutorial-step">
        <span class="tutorial-step-number">{{ String(index + 1).padStart(2, "0") }}</span>
        <div class="tutorial-step-content">
          <h2>{{ step.title }}</h2>
          <p>{{ step.description }}</p>
        </div>
        <a-button @click="router.push(step.path)">{{ step.action }}</a-button>
      </li>
    </ol>
  </main>
</template>

<script lang="tsx" setup>
import { useRouter } from "vue-router";
import { useI18n } from "/@/locales";

const { t } = useI18n();
const router = useRouter();

const steps = [
  { title: t("octo.tutorial.repositoryTitle"), description: t("octo.tutorial.repositoryDescription"), action: t("octo.tutorial.configure"), path: "/sys/repository" },
  { title: t("octo.tutorial.accessTitle"), description: t("octo.tutorial.accessDescription"), action: t("octo.tutorial.configure"), path: "/sys/access" },
  { title: t("octo.tutorial.sourceTitle"), description: t("octo.tutorial.sourceDescription"), action: t("octo.tutorial.configure"), path: "/sys/source" },
  { title: t("octo.tutorial.planTitle"), description: t("octo.tutorial.planDescription"), action: t("octo.tutorial.configure"), path: "/sys/plan" },
  { title: t("octo.tutorial.runTitle"), description: t("octo.tutorial.runDescription"), action: t("octo.tutorial.viewLogs"), path: "/sys/plan/runs" },
  { title: t("octo.tutorial.restoreTitle"), description: t("octo.tutorial.restoreDescription"), action: t("octo.tutorial.openRestore"), path: "/sys/restore-task" }
];
</script>

<style lang="less">
.tutorial-page {
  min-height: 100%;
  padding: 40px clamp(20px, 5vw, 72px);
  background: #fff;
  color: #18283e;
}

.tutorial-header,
.tutorial-steps {
  max-width: 920px;
  margin-right: auto;
  margin-left: auto;
}

.tutorial-header {
  padding-bottom: 26px;
  border-bottom: 1px solid #d9e0e8;
}

.tutorial-header h1 {
  margin: 0 0 8px;
  color: #18283e;
  font-size: 28px;
  font-weight: 600;
}

.tutorial-header p,
.tutorial-step-content p {
  margin: 0;
  color: #65758a;
  font-size: 14px;
  line-height: 1.7;
}

.tutorial-steps {
  padding: 0;
  margin-top: 8px;
  list-style: none;
}

.tutorial-step {
  display: grid;
  grid-template-columns: 54px minmax(0, 1fr) auto;
  align-items: center;
  gap: 20px;
  min-height: 108px;
  border-bottom: 1px solid #e4e9ef;
}

.tutorial-step-number {
  color: #0068c9;
  font-size: 18px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.tutorial-step-content h2 {
  margin: 0 0 5px;
  color: #18283e;
  font-size: 16px;
  font-weight: 600;
}

.tutorial-step :deep(.ant-btn) {
  min-width: 100px;
}

@media (max-width: 640px) {
  .tutorial-page {
    padding: 28px 18px;
  }

  .tutorial-step {
    grid-template-columns: 38px minmax(0, 1fr);
    gap: 12px;
    padding: 18px 0;
  }

  .tutorial-step :deep(.ant-btn) {
    grid-column: 2;
    justify-self: start;
  }
}
</style>
