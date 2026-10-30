<template>
  <section class="about-page">
    <div class="about-header">
      <div class="brand-mark"><img :src="envRef.LOGO_PATH" alt="OctoBack logo" /></div>
      <div>
        <div class="eyebrow">{{ t("octo.about.eyebrow") }}</div>
        <h1>{{ t("octo.about.headline") }}</h1>
        <p>{{ t("octo.about.intro") }}</p>
      </div>
    </div>
    <div class="about-grid">
      <article>
        <h2>{{ t("octo.about.positioning") }}</h2>
        <p>{{ t("octo.about.positioningText") }}</p>
      </article>
      <article>
        <h2>{{ t("octo.about.principles") }}</h2>
        <ul>
          <li>{{ t("octo.about.controllable") }}</li>
          <li>{{ t("octo.about.reliable") }}</li>
          <li>{{ t("octo.about.lightweight") }}</li>
        </ul>
      </article>
      <article>
        <h2>{{ t("octo.about.gettingStarted") }}</h2>
        <p>{{ t("octo.about.gettingStartedText") }}</p>
        <a-button type="primary" @click="router.push('/sys/repository')">{{ t("octo.about.goToRepository") }}</a-button>
      </article>
    </div>
    <footer>{{ t("octo.about.footer") }} · v{{ version }}</footer>
  </section>
</template>
<script lang="ts" setup>
import { ref } from "vue";
import { useRouter } from "vue-router";
import { env } from "/@/utils/util.env";
import { useI18n } from "/@/locales";
const { t } = useI18n();
const router = useRouter();
const envRef = ref(env);
const version = import.meta.env.VITE_APP_VERSION;
</script>
<style lang="less" scoped>
.about-page {
  min-height: 100%;
  padding: 54px clamp(24px, 7vw, 100px);
  background: #f5f8fc;
  color: #18283e;
}
.about-header {
  display: flex;
  align-items: center;
  gap: 28px;
  max-width: 960px;
  margin: 0 auto 48px;
}
.brand-mark {
  display: grid;
  place-items: center;
  flex: 0 0 94px;
  width: 94px;
  height: 94px;
  border-radius: 20px;
  background: #fff;
  box-shadow: 0 10px 30px #b8cde540;
}
.brand-mark img {
  width: 62px;
  height: 62px;
}
.eyebrow {
  color: #3178d4;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.14em;
}
h1 {
  margin: 9px 0 12px;
  font-size: clamp(28px, 4vw, 44px);
  line-height: 1.2;
}
.about-header p {
  max-width: 650px;
  margin: 0;
  color: #65758a;
  font-size: 16px;
  line-height: 1.8;
}
.about-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
  max-width: 960px;
  margin: 0 auto;
}
.about-grid article {
  padding: 25px;
  border: 1px solid #e0e8f1;
  border-radius: 10px;
  background: #fff;
}
.about-grid h2 {
  margin: 0 0 12px;
  font-size: 18px;
}
.about-grid p,
li {
  color: #65758a;
  font-size: 14px;
  line-height: 1.8;
}
.about-grid ul {
  padding-left: 19px;
  margin: 0;
}
.about-grid :deep(.ant-btn) {
  margin-top: 8px;
}
footer {
  max-width: 960px;
  margin: 42px auto 0;
  color: #9aa8b8;
  font-size: 12px;
}
@media (max-width: 760px) {
  .about-header {
    align-items: flex-start;
    flex-direction: column;
  }
  .about-grid {
    grid-template-columns: 1fr;
  }
}
</style>
