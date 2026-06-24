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
    name: "engineer",
    displayName: "工兵蓝",
    desc: "安工大学子定制配色",
    colors: {
      "--page-bg": "#F5F7FA",
      "--card-bg": "#FFFFFF",
      "--card-bg-alt": "#EDF0F5",
      "--border-bg": "#D8DEE8",
      "--terracotta": "#1A4A7A",
      "--terracotta-light": "#3A6A9A",
      "--terracotta-dark": "#002D5A",
      "--terracotta-rgb": "26, 74, 122",
      "--sage": "#4A7AAC",
      "--sage-light": "#7A9EC4",
      "--sage-rgb": "74, 122, 172",
      "--indigo": "#C4883A",
      "--indigo-light": "#D4A060",
      "--indigo-rgb": "196, 136, 58",
      "--success": "#3A8A5A",
      "--warning": "#D4A030",
      "--error": "#C04030",
      "--info": "#5A7A9A",
    },
    preview: {
      primary: "#1A4A7A",
      secondary: "#4A7AAC",
      accent: "#C4883A",
      bg: "#F5F7FA",
    },
  },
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
    name: "lavender",
    displayName: "薰衣草紫",
    desc: "淡雅温柔的薰衣草色系",
    colors: {
      "--page-bg": "#F5F0F6",
      "--card-bg": "#FBF8FC",
      "--card-bg-alt": "#EDE6F0",
      "--border-bg": "#E0D6E4",
      "--terracotta": "#9B7BA8",
      "--terracotta-light": "#B89EC4",
      "--terracotta-dark": "#7A5C87",
      "--terracotta-rgb": "155, 123, 168",
      "--sage": "#B8A8C4",
      "--sage-light": "#D0C4D8",
      "--sage-rgb": "184, 168, 196",
      "--indigo": "#7B6B8C",
      "--indigo-light": "#9E8DAC",
      "--indigo-rgb": "123, 107, 140",
      "--success": "#B8A8C4",
      "--warning": "#D4B5A0",
      "--error": "#C49098",
      "--info": "#9E8DAC",
    },
    preview: {
      primary: "#9B7BA8",
      secondary: "#B8A8C4",
      accent: "#7B6B8C",
      bg: "#F5F0F6",
    },
  },
  {
    name: "ocean",
    displayName: "海洋蓝",
    desc: "深邃宁静的海洋色系",
    colors: {
      "--page-bg": "#EEF2F6",
      "--card-bg": "#F5F8FA",
      "--card-bg-alt": "#E4EAF0",
      "--border-bg": "#D5DDE4",
      "--terracotta": "#4A7A9E",
      "--terracotta-light": "#6E9AB8",
      "--terracotta-dark": "#2D5E80",
      "--terracotta-rgb": "74, 122, 158",
      "--sage": "#6E9AB8",
      "--sage-light": "#96B8D0",
      "--sage-rgb": "110, 154, 184",
      "--indigo": "#3A5A7A",
      "--indigo-light": "#5E7E9E",
      "--indigo-rgb": "58, 90, 122",
      "--success": "#4A9E7A",
      "--warning": "#D4A55A",
      "--error": "#C4725A",
      "--info": "#5E7E9E",
    },
    preview: {
      primary: "#4A7A9E",
      secondary: "#6E9AB8",
      accent: "#3A5A7A",
      bg: "#EEF2F6",
    },
  },
  {
    name: "mint",
    displayName: "薄荷绿",
    desc: "清凉舒爽的薄荷色系",
    colors: {
      "--page-bg": "#EEF6F2",
      "--card-bg": "#F5FAF8",
      "--card-bg-alt": "#E4F0EA",
      "--border-bg": "#D5E4DA",
      "--terracotta": "#5A9E82",
      "--terracotta-light": "#7EB8A0",
      "--terracotta-dark": "#3A8066",
      "--terracotta-rgb": "90, 158, 130",
      "--sage": "#7EB8A0",
      "--sage-light": "#A0D0BA",
      "--sage-rgb": "126, 184, 160",
      "--indigo": "#4A7A6A",
      "--indigo-light": "#6E9E8A",
      "--indigo-rgb": "74, 122, 106",
      "--success": "#5A9E82",
      "--warning": "#C4B05A",
      "--error": "#C49072",
      "--info": "#6E9E8A",
    },
    preview: {
      primary: "#5A9E82",
      secondary: "#7EB8A0",
      accent: "#4A7A6A",
      bg: "#EEF6F2",
    },
  },
  {
    name: "sakura",
    displayName: "樱花粉",
    desc: "烂漫柔和的樱花色系",
    colors: {
      "--page-bg": "#FDF5F5",
      "--card-bg": "#FEFAFA",
      "--card-bg-alt": "#F8ECEC",
      "--border-bg": "#EEDDDD",
      "--terracotta": "#D48A9A",
      "--terracotta-light": "#E0A8B4",
      "--terracotta-dark": "#B86A7A",
      "--terracotta-rgb": "212, 138, 154",
      "--sage": "#D4AABA",
      "--sage-light": "#E0C4CE",
      "--sage-rgb": "212, 170, 186",
      "--indigo": "#B88A9A",
      "--indigo-light": "#CEA8B4",
      "--indigo-rgb": "184, 138, 154",
      "--success": "#D4AABA",
      "--warning": "#E0C09A",
      "--error": "#D4808A",
      "--info": "#CEA8B4",
    },
    preview: {
      primary: "#D48A9A",
      secondary: "#D4AABA",
      accent: "#B88A9A",
      bg: "#FDF5F5",
    },
  },
  {
    name: "mist",
    displayName: "夕雾灰",
    desc: "朦胧雅致的灰蓝色系",
    colors: {
      "--page-bg": "#F0F2F4",
      "--card-bg": "#F6F8FA",
      "--card-bg-alt": "#E6E8EC",
      "--border-bg": "#D8DCE0",
      "--terracotta": "#7A8A9E",
      "--terracotta-light": "#9AABB8",
      "--terracotta-dark": "#5A6A7E",
      "--terracotta-rgb": "122, 138, 158",
      "--sage": "#9AABB8",
      "--sage-light": "#B4C4CE",
      "--sage-rgb": "154, 171, 184",
      "--indigo": "#6A7A8E",
      "--indigo-light": "#8A9AAC",
      "--indigo-rgb": "106, 122, 142",
      "--success": "#8A9A7E",
      "--warning": "#C4B08A",
      "--error": "#C4908A",
      "--info": "#8A9AAC",
    },
    preview: {
      primary: "#7A8A9E",
      secondary: "#9AABB8",
      accent: "#6A7A8E",
      bg: "#F0F2F4",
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

  /** 根视图样式：只含直接 CSS 属性，CSS 变量由 page-meta 注入到 page 元素 */
  const rootStyle = computed<Record<string, string>>(() => ({
    "background-color": theme.value.colors["--page-bg"],
  }));

  /** 适用当前主题的 CSS 字符串（用于 <page-meta page-style>） */
  const pageStyle = computed<string>(() => {
    const bg = theme.value.colors["--page-bg"];
    return (
      Object.entries(theme.value.colors)
        .map(([key, value]) => `${key}: ${value};`)
        .join(" ") + ` background-color: ${bg};`
    );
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
