import { defineStore } from "pinia";
import { ref, computed } from "vue";

/** 单个主题定义 */
export interface ThemeDefinition {
  name: string;
  displayName: string;
  desc: string;
  colors: Record<string, string>;
  /** 预览色块 */
  preview: {
    primary: string;
    secondary: string;
    accent: string;
    bg: string;
  };
}

/**
 * 所有主题
 * 每个主题定义完整的 CSS 自定义属性值，包括 RGB 分量（用于 rgba() 透明色）
 */
const THEMES: ThemeDefinition[] = [
  {
    name: "default",
    displayName: "陶土暖棕",
    desc: "温暖自然的亚麻色系",
    colors: {
      "--page-bg": "#F5F1EB",
      "--card-bg": "#FAF8F5",
      "--card-bg-alt": "#EDE8DF",
      "--border-bg": "#E0D8CA",
      "--terracotta": "#C4785A",
      "--terracotta-light": "#D99B7D",
      "--terracotta-dark": "#A65D42",
      "--terracotta-rgb": "196, 120, 90",
      "--sage": "#8B9A7D",
      "--sage-light": "#A8B59C",
      "--sage-rgb": "139, 154, 125",
      "--indigo": "#5B6B8C",
      "--indigo-light": "#7D8DA8",
      "--indigo-rgb": "91, 107, 140",
      "--success": "#8B9A7D",
      "--warning": "#D4A55A",
      "--error": "#C4725A",
      "--info": "#7D8DA8",
    },
    preview: {
      primary: "#C4785A",
      secondary: "#8B9A7D",
      accent: "#5B6B8C",
      bg: "#F5F1EB",
    },
  },
  {
    name: "sage",
    displayName: "草木绿",
    desc: "清新自然的草木色系",
    colors: {
      "--page-bg": "#F0F4ED",
      "--card-bg": "#F7FAF5",
      "--card-bg-alt": "#E6EBE2",
      "--border-bg": "#D9E0D0",
      "--terracotta": "#7D9B7A",
      "--terracotta-light": "#9BB599",
      "--terracotta-dark": "#5E7A5B",
      "--terracotta-rgb": "125, 155, 122",
      "--sage": "#6B8F6E",
      "--sage-light": "#8AAA8D",
      "--sage-rgb": "107, 143, 110",
      "--indigo": "#5B6B8C",
      "--indigo-light": "#7D8DA8",
      "--indigo-rgb": "91, 107, 140",
      "--success": "#6B8F6E",
      "--warning": "#D4A55A",
      "--error": "#C4725A",
      "--info": "#7D8DA8",
    },
    preview: {
      primary: "#7D9B7A",
      secondary: "#6B8F6E",
      accent: "#5B6B8C",
      bg: "#F0F4ED",
    },
  },
  {
    name: "indigo",
    displayName: "静谧蓝",
    desc: "沉静稳重的靛蓝色系",
    colors: {
      "--page-bg": "#F0F2F6",
      "--card-bg": "#F5F6FA",
      "--card-bg-alt": "#E2E5ED",
      "--border-bg": "#D5D9E0",
      "--terracotta": "#6B7FA8",
      "--terracotta-light": "#8D9EBB",
      "--terracotta-dark": "#4A5D82",
      "--terracotta-rgb": "107, 127, 168",
      "--sage": "#7D8DA8",
      "--sage-light": "#9BACC4",
      "--sage-rgb": "125, 141, 168",
      "--indigo": "#5B6B8C",
      "--indigo-light": "#7D8DA8",
      "--indigo-rgb": "91, 107, 140",
      "--success": "#7D8DA8",
      "--warning": "#D4A55A",
      "--error": "#C4725A",
      "--info": "#6B7FA8",
    },
    preview: {
      primary: "#6B7FA8",
      secondary: "#7D8DA8",
      accent: "#5B6B8C",
      bg: "#F0F2F6",
    },
  },
  {
    name: "amber",
    displayName: "琥珀金",
    desc: "温暖明亮的琥珀色系",
    colors: {
      "--page-bg": "#F6F2EB",
      "--card-bg": "#FAF6F1",
      "--card-bg-alt": "#EDE6DF",
      "--border-bg": "#E0D8CA",
      "--terracotta": "#C49A5A",
      "--terracotta-light": "#D9B87D",
      "--terracotta-dark": "#A67D42",
      "--terracotta-rgb": "196, 154, 90",
      "--sage": "#A89B7D",
      "--sage-light": "#BAB09C",
      "--sage-rgb": "168, 155, 125",
      "--indigo": "#8C7B5B",
      "--indigo-light": "#A89B7D",
      "--indigo-rgb": "140, 123, 91",
      "--success": "#A89B7D",
      "--warning": "#D4A55A",
      "--error": "#C4725A",
      "--info": "#8C7B5B",
    },
    preview: {
      primary: "#C49A5A",
      secondary: "#A89B7D",
      accent: "#8C7B5B",
      bg: "#F6F2EB",
    },
  },
  {
    name: "engineer",
    displayName: "工兵蓝",
    desc: "安工大学子定制配色",
    colors: {
      "--page-bg": "#FFFFFF",
      "--card-bg": "#FAFAFA",
      "--card-bg-alt": "#F0F0F0",
      "--border-bg": "#E0E0E0",
      "--terracotta": "#003366",
      "--terracotta-light": "#1A4A7A",
      "--terracotta-dark": "#002244",
      "--terracotta-rgb": "0, 51, 102",
      "--sage": "#4A90E2",
      "--sage-light": "#7AB5F0",
      "--sage-rgb": "74, 144, 226",
      "--indigo": "#E67E22",
      "--indigo-light": "#F0A050",
      "--indigo-rgb": "230, 126, 34",
      "--success": "#4A90E2",
      "--warning": "#E67E22",
      "--error": "#C0392B",
      "--info": "#003366",
    },
    preview: {
      primary: "#003366",
      secondary: "#4A90E2",
      accent: "#E67E22",
      bg: "#FFFFFF",
    },
  },
  {
    name: "pink-white",
    displayName: "粉白",
    desc: "干净清爽的粉白配色",
    colors: {
      "--page-bg": "#FFFFFF",
      "--card-bg": "#FEFCFD",
      "--card-bg-alt": "#F8F0F2",
      "--border-bg": "#E8E0E2",
      "--terracotta": "#F0A0B4",
      "--terracotta-light": "#F5C0D0",
      "--terracotta-dark": "#D88098",
      "--terracotta-rgb": "240, 160, 180",
      "--sage": "#F5C8D4",
      "--sage-light": "#F8DCE4",
      "--sage-rgb": "245, 200, 212",
      "--indigo": "#E8A0B4",
      "--indigo-light": "#F0C0D0",
      "--indigo-rgb": "232, 160, 180",
      "--success": "#F5C8D4",
      "--warning": "#E8C8A0",
      "--error": "#E09098",
      "--info": "#E8A0B4",
    },
    preview: {
      primary: "#F0A0B4",
      secondary: "#F5C8D4",
      accent: "#E8A0B4",
      bg: "#FFFFFF",
    },
  },
];

const STORAGE_KEY = "campus_theme";

/** 获取存储的主题名 */
function loadTheme(): string {
  try {
    return uni.getStorageSync(STORAGE_KEY) || "default";
  } catch {
    return "default";
  }
}

/** 持久化主题名 */
function saveTheme(name: string) {
  try {
    uni.setStorageSync(STORAGE_KEY, name);
  } catch {
    // ignore
  }
}

/** CSS 变量对象转为 inline style 对象 */
function varsToStyle(colors: Record<string, string>): Record<string, string> {
  const style: Record<string, string> = {};
  for (const [key, value] of Object.entries(colors)) {
    style[key] = value;
  }
  return style;
}

/** 按名称查找主题 */
function findTheme(name: string): ThemeDefinition {
  return THEMES.find((t) => t.name === name) || THEMES[0];
}

export const useThemeStore = defineStore("theme", () => {
  const current = ref<string>(loadTheme());

  /** 当前主题定义 */
  const theme = computed<ThemeDefinition>(() => findTheme(current.value));

  /** 所有可用主题 */
  const themes = computed<ThemeDefinition[]>(() => THEMES);

  /** 适用当前主题的 inline style 对象（用于绑定到根视图） */
  const cssVarStyle = computed<Record<string, string>>(() =>
    varsToStyle(theme.value.colors),
  );

  /** 根视图样式：CSS 变量 + 直接 backgroundColor（绕过小程序 CSS 变量继承问题） */
  const rootStyle = computed<Record<string, string>>(() => ({
    ...varsToStyle(theme.value.colors),
    backgroundColor: theme.value.colors['--page-bg'],
  }));

  /** 适用当前主题的 CSS 字符串（用于 <page-meta page-style>） */
  const pageStyle = computed<string>(() => {
    const bg = theme.value.colors['--page-bg'];
    return Object.entries(theme.value.colors)
      .map(([key, value]) => `${key}: ${value};`)
      .join(" ") + ` background-color: ${bg};`;
  });

  /** 切换主题 */
  function setTheme(name: string) {
    const t = findTheme(name);
    current.value = t.name;
    saveTheme(t.name);
    applyThemeToPage(t);
  }

  return {
    current,
    theme,
    themes,
    cssVarStyle,
    rootStyle,
    pageStyle,
    setTheme,
  };
});

/** 将主题 CSS 变量应用到全局 page 元素 */
export function applyThemeToPage(t: ThemeDefinition) {
  const vars = t.colors;

  // #ifdef H5
  // H5 平台：直接设置 document 的 CSS 变量，所有页面自动生效
  try {
    const root = document.documentElement;
    for (const [key, value] of Object.entries(vars)) {
      root.style.setProperty(key, value);
    }
  } catch (e) {
    console.warn("[Theme] applyThemeToPage failed:", e);
  }
  // #endif

  // #ifdef MP-WEIXIN
  // 微信小程序无法直接操作 page 元素，各页面通过 :style 绑定 cssVarStyle
  // #endif
}
