import { onShow } from "@dcloudio/uni-app";
import { useNavigationStore } from "@/stores/navigation";

export function usePageRoute(route: string) {
  const navigationStore = useNavigationStore();

  onShow(() => {
    navigationStore.setCurrentRoute(route);
  });
}
