import { onPullDownRefresh } from "@dcloudio/uni-app";
import { ref } from "vue";

import { jwxtApi } from "@/api";
import { ROUTES } from "@/constants";
import { getCurrentSemester, getSemesterList } from "@/utils/semester";

import type { JwxtGrade, JwxtGradeDetail } from "@/api/types";

const GPA_RANGE_MAP: [number, string][] = [
  [4.35, "96-100"],
  [4.0, "90-95"],
  [3.65, "85-89"],
  [3.2, "80-84"],
  [2.7, "75-79"],
  [2.15, "70-74"],
  [0.9, "60-69"],
  [-Infinity, "<60"],
];

export const semesterOptions = [
  { value: "", label: "全部学期" },
  ...getSemesterList(8).map((sem) => ({ value: sem, label: sem })),
];

export const courseTypes = [
  { value: "", label: "全部类型" },
  { value: "01", label: "公共课" },
  { value: "02", label: "公共基础课" },
  { value: "03", label: "专业基础课" },
  { value: "04", label: "专业课" },
  { value: "05", label: "专业选修课" },
  { value: "06", label: "公共选修课" },
  { value: "07", label: "选修课" },
  { value: "08", label: "方向必修课" },
  { value: "09", label: "方向限选课" },
  { value: "10", label: "必修课" },
  { value: "11", label: "任选课" },
  { value: "12", label: "方向选修课" },
  { value: "13", label: "限选课" },
  { value: "15", label: "专业限选课" },
  { value: "16", label: "通识教育" },
  { value: "17", label: "学科大类平台课" },
  { value: "18", label: "集中性实践教学环节" },
  { value: "99", label: "其它" },
];

export function useGrades() {
  const loading = ref(false);
  const gradeList = ref<JwxtGrade[]>([]);
  const courseName = ref("");

  const currentSem = getCurrentSemester();
  const currentSemester = ref(currentSem.current);
  const currentSemesterName = ref(currentSem.current);
  const currentType = ref("");
  const currentTypeName = ref("全部类型");

  // 弹窗状态
  const showSemesterPicker = ref(false);
  const showTypePicker = ref(false);
  const showDetailModal = ref(false);
  const detailLoading = ref(false);
  const detailData = ref<JwxtGradeDetail | null>(null);
  const detailError = ref("");
  const detailCourseName = ref("");

  // ===== 分数工具函数 =====
  function getScoreLevel(score: string): string {
    const s = score.trim();
    if (s.startsWith("优")) {
      return "excellent";
    }
    if (s.startsWith("良")) {
      return "good";
    }
    if (s.startsWith("中")) {
      return "medium";
    }
    if (s.startsWith("及格")) {
      return "pass";
    }
    if (s.startsWith("不及格")) {
      return "fail";
    }
    const num = parseFloat(score);
    if (isNaN(num)) {
      return "unknown";
    }
    if (num >= 90) {
      return "excellent";
    }
    if (num >= 80) {
      return "good";
    }
    if (num >= 70) {
      return "medium";
    }
    if (num >= 60) {
      return "pass";
    }
    return "fail";
  }

  function getScoreLabel(score: string): string {
    const s = score.trim();
    if (s.startsWith("优")) {
      return "优秀";
    }
    if (s.startsWith("良")) {
      return "良好";
    }
    if (s.startsWith("中")) {
      return "中等";
    }
    if (s.startsWith("及格")) {
      return "及格";
    }
    if (s.startsWith("不及格")) {
      return "不及格";
    }
    const num = parseFloat(score);
    if (isNaN(num)) {
      return "";
    }
    if (num >= 90) {
      return "优秀";
    }
    if (num >= 80) {
      return "良好";
    }
    if (num >= 70) {
      return "中等";
    }
    if (num >= 60) {
      return "及格";
    }
    return "不及格";
  }

  function getRangeFromGPA(gpa: string): string | null {
    const g = parseFloat(gpa);
    if (isNaN(g)) {
      return null;
    }
    for (const [threshold, range] of GPA_RANGE_MAP) {
      if (g >= threshold) {
        return range;
      }
    }
    return null;
  }

  function displayScore(item: JwxtGrade): string {
    const score = item.score?.trim();
    if (!score || score === "未评教") {
      if (item.gpa) {
        const range = getRangeFromGPA(item.gpa);
        if (range) {
          return range;
        }
      }
    }
    return score || "";
  }

  function parseRatio(ratio: string): number {
    return parseFloat(ratio.replace("%", "")) || 0;
  }

  function weightedScore(score: string, ratio: string): string {
    const s = parseFloat(score);
    const r = parseRatio(ratio);
    if (isNaN(s) || !r) {
      return "0";
    }
    return ((s * r) / 100).toFixed(1);
  }

  function ratioPercent(ratio: string): string {
    return ratio || "0%";
  }

  // ===== 数据请求 =====
  async function fetchGrades() {
    loading.value = true;
    try {
      const res = await jwxtApi.getGrades({
        semester: currentSemester.value || undefined,
        course: courseName.value || undefined,
        type: currentType.value || undefined,
      });
      gradeList.value = ((res || []).filter(
        (item) => item.serial_number && item.serial_number !== "未查询到数据",
      )).map((item, index) => ({
        ...item,
        animDelay: ((index % 10) * 0.06) + 's',
      })) as JwxtGrade[]
    } catch {
      gradeList.value = [];
    } finally {
      loading.value = false;
    }
  }

  function onRefresh() {
    fetchGrades().finally(() => {
      uni.stopPullDownRefresh();
    });
  }

  function goBind() {
    uni.navigateTo({ url: ROUTES.USER_BIND });
  }

  // ===== 筛选 =====
  function selectSemester(sem: { value: string; label: string }) {
    currentSemester.value = sem.value;
    currentSemesterName.value = sem.label;
    showSemesterPicker.value = false;
    fetchGrades();
  }

  function selectType(type: { value: string; label: string }) {
    currentType.value = type.value;
    currentTypeName.value = type.label;
    showTypePicker.value = false;
    fetchGrades();
  }

  function handleSearch() {
    fetchGrades();
  }

  // ===== 明细 =====
  async function showDetail(item: JwxtGrade) {
    if (!item.jx0404id || !item.cj0708id) {
      uni.showToast({ title: "暂无详细成绩数据", icon: "none" });
      return;
    }
    showDetailModal.value = true;
    detailLoading.value = true;
    detailData.value = null;
    detailError.value = "";
    detailCourseName.value = item.course_name || "";
    try {
      const res = await jwxtApi.getGradeDetail({
        jx0404id: item.jx0404id,
        cj0708id: item.cj0708id,
        zcj: item.zcj || "",
      });
      detailData.value = res;
    } catch (error: any) {
      detailError.value = error?.message || "查询失败";
    } finally {
      detailLoading.value = false;
    }
  }

  return {
    loading,
    gradeList,
    courseName,
    currentSemester,
    currentSemesterName,
    currentType,
    currentTypeName,
    showSemesterPicker,
    showTypePicker,
    showDetailModal,
    detailLoading,
    detailData,
    detailError,
    detailCourseName,
    getScoreLevel,
    getScoreLabel,
    displayScore,
    weightedScore,
    ratioPercent,
    fetchGrades,
    onRefresh,
    goBind,
    selectSemester,
    selectType,
    handleSearch,
    showDetail,
  };
}
