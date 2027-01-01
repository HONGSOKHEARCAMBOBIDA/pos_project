import { createRouter, createWebHistory } from "vue-router";
import MainLayout from "@/layouts/MainLayout.vue";
import { useAuthStore } from "@/stores/auth";

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: "/login",
      name: "login",
      component: () => import("@/views/Login.vue"),
      meta: { public: true },
    },
    {
      path: "/",
      component: MainLayout,
      children: [
        {
          path: "",
          name: "dashboard",
          component: () => import("@/views/DashboardView.vue"),
        },
        {
          path: "about",
          name: "about",
          component: () => import("@/views/AboutView.vue"),
        },
        {
          path: "user",
          name: "user",
          component: () => import("@/views/UserView.vue"),
        },
        {
          path: "category",
          name: "category",
          component: () => import("@/views/Category.vue"),
        },
        {
          path: "product",
          name: "product",
          component: () => import("@/views/Product.vue"),
        },
        {
          path: "/product/:id/unit",
          name: "ProductUnit",
          component: () => import("@/views/ProductUnit.vue"),
        },
        {
          path: "customer",
          name: "customer",
          component: () => import("@/views/Customer.vue"),
        },
        {
          path: "supplier",
          name: "supplier",
          component: () => import("@/views/Supplier.vue"),
        },
        {
          path: "sales",
          name: "sales",
          component: () => import("@/views/SaleView.vue"),
        },
        {
          path: "salespending",
          name: "salespending",
          component: () => import("@/views/SaleViewPending.vue"),
        },
        {
          path: "payment",
          name: "payment",
          component: () => import("@/views/Payment.vue"),
        },
        {
          path: "sales/new",
          name: "sales/new",
          component: () => import("@/views/SaleCreateView.vue"),
        },
        {
          path: "/purchases",
          name: "purchases",
          component: () => import("@/views/Purchase.vue"),
        },
        {
          path: "/stock-movements",
          name: "stock-movements",
          component: () => import("@/views/Stock.vue"),
        },
        {
          path: "/salereport",
          name: "salereport",
          component: () => import("@/views/SaleReport.vue"),
        },
        {
          path: "/salereportmonthly",
          name: "salereportmonthly",
          component: () => import("@/views/SaleMonthly.vue"),
        },
      ],
    },

    // Anything else shows the 404 page.
    {
      path: "/:pathMatch(.*)*",
      name: "not-found",
      component: () => import("@/views/NotFoundView.vue"),
      meta: { public: true },
    },
  ],
});

router.beforeEach((to) => {
  const auth = useAuthStore();

  // Not logged in and the page is protected -> go to login
  if (!to.meta.public && !auth.isLoggedIn) {
    return {
      name: "login",
      query: to.fullPath !== "/" ? { redirect: to.fullPath } : undefined,
    };
  }

  // Already logged in -> don't show the login page again
  if (to.name === "login" && auth.isLoggedIn) {
    return { name: "sales" };
  }
});

export default router;
