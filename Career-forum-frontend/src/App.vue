<template>
  <div id="app">
    <HeadBar />
    <div class="page">
      <router-view />
    </div>
  </div>
</template>

<script>
import HeadBar from "@/components/HeadBar.vue";
export default {
  components: {
    HeadBar
  }
};
</script>

<style lang="less">
:root {
  --page: #eef2f8;
  --card: #ffffff;
  --line: #dfe6f1;
  --text: #18233a;
  --text-2: #3d4a62;
  --sub: #66728a;
  --muted: #98a2b8;
  --acc: #2563eb;
  --acc-hover: #1d4fd8;
  --acc-2: #1e40af;
  --acc-soft: #3b82f6;
  --chip: #e3ecff;
  --chip-text: #1e40af;
  --q-bg: #fff1df;
  --q-text: #9a5300;
  --s-bg: #e1f6ea;
  --s-text: #16794a;
  --danger: #c2372f;
  --danger-bg: #fdecea;
  --radius: 10px;
  --header-h: 60px;
}

*,
*::before,
*::after {
  box-sizing: border-box;
}

html,
body {
  margin: 0;
  padding: 0;
  min-height: 100%;
  background: var(--page);
  color: var(--text);
  font-family: -apple-system, BlinkMacSystemFont, "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", "Segoe UI", sans-serif;
  font-size: 14px;
  line-height: 1.5;
  -webkit-font-smoothing: antialiased;
}

h1, h2, h3, h4, h5, h6, p, ul, ol, li {
  margin: 0;
  padding: 0;
}

ul, ol {
  list-style: none;
}

a {
  color: inherit;
  text-decoration: none;
}

button,
input,
textarea,
select {
  font: inherit;
  color: inherit;
}

button {
  cursor: pointer;
}

.page {
  padding-top: var(--header-h);
  min-height: 100vh;
}

/* 通用卡片和按钮 */
.card {
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: var(--radius);
}

.btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 34px;
  padding: 0 16px;
  border-radius: 17px;
  border: 1px solid var(--line);
  background: var(--card);
  color: var(--text);
  font-size: 13px;
  white-space: nowrap;
  transition: background 0.15s, border-color 0.15s, color 0.15s;

  &:hover {
    border-color: var(--acc);
    color: var(--acc);
  }

  &.btn-primary {
    background: var(--acc);
    border-color: var(--acc);
    color: #fff;

    &:hover {
      background: var(--acc-hover);
      border-color: var(--acc-hover);
      color: #fff;
    }
  }

  &:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
}

.chip {
  display: inline-block;
  font-size: 12px;
  line-height: 18px;
  padding: 1px 9px;
  border-radius: 10px;
  background: var(--chip);
  color: var(--chip-text);
  white-space: nowrap;
}

.avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: var(--chip);
  color: var(--chip-text);
  font-weight: 500;
  flex: none;
}

.form-error {
  margin-top: 12px;
  padding: 8px 12px;
  border-radius: 8px;
  background: var(--danger-bg);
  color: var(--danger);
  font-size: 13px;
}
</style>
