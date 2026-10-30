export const aboutResource = [
  {
    title: "octo.nav.about",
    name: "about",
    path: "/about",
    redirect: "/about/index",
    meta: { icon: "lucide:circle-help", order: 9999 },
    children: [
      {
        title: "octo.nav.about",
        name: "aboutIndex",
        path: "/about/index",
        component: "/framework/about/index.vue",
        meta: { icon: "lucide:info" }
      }
    ]
  }
];
export default aboutResource;
