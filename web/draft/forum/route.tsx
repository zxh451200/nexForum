// Route configuration for forum pages
import type { ModuleRoute } from "@/framework/types";

export const routes: ModuleRoute[] = [
  {
    path: "topics",
    component: () => import("./TopicsPages").then(m => m.TopicsListPage),
    meta: {
      title: "Topics",
      menu: true,
      menuLabel: "Topics",
      perm: null, // Public access
    },
  },
  {
    path: "topics/new",
    component: () => import("./TopicsPages").then(m => m.CreateTopicPage),
    meta: {
      title: "Create Topic",
      menu: false,
      perm: "topic:create",
    },
  },
  {
    path: "topics/:id",
    component: () => import("./TopicsPages").then(m => m.TopicDetailPage),
    meta: {
      title: "Topic Detail",
      menu: false,
      perm: null,
    },
  },
];
