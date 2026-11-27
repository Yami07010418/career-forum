<template>
  <svg
    class="icon"
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <path v-for="(d, i) in paths" :key="i" :d="d" />
  </svg>
</template>

<script>
// 线性图标（路径风格参考 Tabler Icons，MIT 协议）
const circle = (cx, cy, r) => `M${cx - r} ${cy}a${r} ${r} 0 1 0 ${r * 2} 0a${r} ${r} 0 1 0 ${-r * 2} 0`;

const ICONS = {
  search: [circle(10, 10, 7), "M21 21l-6-6"],
  briefcase: [
    "M3 9a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2h-14a2 2 0 0 1-2-2z",
    "M8 7v-2a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2",
    "M3 13a20 20 0 0 0 18 0"
  ],
  help: [circle(12, 12, 9), "M12 17v.01", "M12 13.5a1.5 1.5 0 0 1 1-1.5a2.6 2.6 0 1 0-3-4"],
  "file-text": [
    "M14 3v4a1 1 0 0 0 1 1h4",
    "M17 21h-10a2 2 0 0 1-2-2v-14a2 2 0 0 1 2-2h7l5 5v11a2 2 0 0 1-2 2z",
    "M9 9h1",
    "M9 13h6",
    "M9 17h6"
  ],
  "caret-up": ["M18 15l-6-6l-6 6h12"],
  "caret-down": ["M6 9l6 6l6-6h-12"],
  flame: [
    "M12 12c2-2.96 0-7-1-8c0 3.038-1.773 4.741-3 6c-1.226 1.26-2 3.24-2 5a6 6 0 1 0 12 0c0-1.532-1.056-3.94-2-5c-1.786 3-2.791 3-4 2z"
  ],
  trophy: ["M8 21h8", "M12 17v4", "M7 4h10", "M17 4v8a5 5 0 0 1-10 0v-8", circle(5, 9, 2), circle(19, 9, 2)],
  "chevron-down": ["M6 9l6 6l6-6"],
  "chevron-left": ["M15 6l-6 6l6 6"],
  "chevron-right": ["M9 6l6 6l-6 6"],
  plus: ["M12 5v14", "M5 12h14"],
  pencil: ["M4 20h4l10.5-10.5a2.828 2.828 0 1 0-4-4l-10.5 10.5v4", "M13.5 6.5l4 4"],
  message: [
    "M8 9h8",
    "M8 13h6",
    "M18 4a3 3 0 0 1 3 3v8a3 3 0 0 1-3 3h-5l-5 3v-3h-2a3 3 0 0 1-3-3v-8a3 3 0 0 1 3-3h12z"
  ],
  users: [
    circle(9, 7, 4),
    "M3 21v-2a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4v2",
    "M16 3.13a4 4 0 0 1 0 7.75",
    "M21 21v-2a4 4 0 0 0-3-3.85"
  ],
  user: [circle(12, 7, 4), "M6 21v-2a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4v2"],
  logout: [
    "M14 8v-2a2 2 0 0 0-2-2h-7a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h7a2 2 0 0 0 2-2v-2",
    "M9 12h12l-3-3",
    "M18 15l3-3"
  ],
  "arrow-up": ["M12 5v14", "M18 11l-6-6", "M6 11l6-6"],
  clock: [circle(12, 12, 9), "M12 7v5l3 3"],
  lock: [
    "M5 13a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2v6a2 2 0 0 1-2 2h-10a2 2 0 0 1-2-2v-6z",
    "M8 11v-4a4 4 0 1 1 8 0v4"
  ],
  hash: ["M5 9h14", "M5 15h14", "M11 4l-4 16", "M17 4l-4 16"],
  inbox: [
    "M4 6a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-12a2 2 0 0 1-2-2z",
    "M4 13h3l3 3h4l3-3h3"
  ],
  x: ["M18 6l-12 12", "M6 6l12 12"],
  building: [
    "M3 21h18",
    "M9 8h1",
    "M9 12h1",
    "M9 16h1",
    "M14 8h1",
    "M14 12h1",
    "M14 16h1",
    "M5 21v-16a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2v16"
  ],
  language: ["M4 5h7", "M9 3v2c0 4.418-2.239 8-5 8", "M5 9c0 2.144 2.952 3.908 6.7 4", "M12 20l4-9l4 9", "M19.1 18h-6.2"],
  home: [
    "M5 12h-2l9-9l9 9h-2",
    "M5 12v7a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-7",
    "M9 21v-6a2 2 0 0 1 2-2h2a2 2 0 0 1 2 2v6"
  ],
  code: ["M7 8l-4 4l4 4", "M17 8l4 4l-4 4", "M14 4l-4 16"],
  world: [circle(12, 12, 9), "M3.6 9h16.8", "M3.6 15h16.8", "M11.5 3a17 17 0 0 0 0 18", "M12.5 3a17 17 0 0 1 0 18"],
  check: ["M5 12l5 5l10-10"],
  bookmark: ["M18 7v14l-6-4l-6 4v-14a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4z"],
  trash: [
    "M4 7l16 0",
    "M10 11l0 6",
    "M14 11l0 6",
    "M5 7l1 12a2 2 0 0 0 2 2h8a2 2 0 0 0 2-2l1-12",
    "M9 7v-3a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v3"
  ],
  "thumb-up": [
    "M7 11v8a1 1 0 0 1-1 1h-2a1 1 0 0 1-1-1v-7a1 1 0 0 1 1-1h3a4 4 0 0 0 4-4v-1a2 2 0 0 1 4 0v5h3a2 2 0 0 1 2 2l-1 5a2 3 0 0 1-2 2h-7a3 3 0 0 1-3-3"
  ]
};

export default {
  name: "Icon",
  props: {
    name: { type: String, required: true },
    size: { type: [Number, String], default: 16 }
  },
  computed: {
    paths() {
      return ICONS[this.name] || [];
    }
  }
};
</script>

<style scoped>
.icon {
  display: inline-block;
  vertical-align: -0.15em;
  flex: none;
}
</style>
