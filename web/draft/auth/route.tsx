// Route configuration for authentication pages
import type { ModuleRoute } from "@/framework/types";

export const routes: ModuleRoute[] = [
  {
    path: "auth/login",
    component: () => import("./AuthPages").then(m => m.LoginPage),
    meta: {
      title: "Login",
      menu: false,
      perm: null,  // Public route, no permission required
      guestOnly: true,  // Only show to non-authenticated users
    },
  },
  {
    path: "auth/register",
    component: () => import("./AuthPages").then(m => m.RegisterPage),
    meta: {
      title: "Register",
      menu: false,
      perm: null,
      guestOnly: true,
    },
  },
  {
    path: "auth/forgot-password",
    component: () => import("./AuthPages").then(m => m.ForgotPasswordPage),
    meta: {
      title: "Forgot Password",
      menu: false,
      perm: null,
      guestOnly: true,
    },
  },
];
