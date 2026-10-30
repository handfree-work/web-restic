import LayoutOutside from "/src/layout/layout-outside.vue";
import Error404 from "/src/views/framework/error/404.vue";
const errorPage = [{ path: "/:pathMatch(.*)*", name: "not-found", component: Error404 }];
export const outsideResource = [
  {
    title: "octo.nav.landing",
    name: "landing",
    path: "/",
    component: "/framework/landing/index.vue",
    meta: { title: "octo.nav.landing" }
  },
  {
    title: "outside",
    name: "outside",
    path: "/outside",
    component: LayoutOutside,
    children: [
      {
        meta: {
          title: "octo.nav.login"
        },
        name: "login",
        path: "/login",
        component: "/framework/login/index.vue"
      },
      {
        meta: {
          title: "octo.nav.register"
        },
        name: "register",
        path: "/register",
        component: "/framework/register/index.vue"
      }
    ]
  },
  ...errorPage
];
