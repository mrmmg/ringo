import { createRouter, createWebHashHistory } from "vue-router";

export const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: "/", component: () => import("./views/HomeView.vue") },
    { path: "/recents", component: () => import("./views/RecentsView.vue") },
    { path: "/recents/details", component: () => import("./views/RecentDetailView.vue") },
    { path: "/contacts", component: () => import("./views/ContactsView.vue") },
    { path: "/call", component: () => import("./views/CallView.vue") },
    { path: "/incoming", component: () => import("./views/IncomingView.vue"), meta: { bare: true } },
    {
      path: "/settings",
      component: () => import("./views/SettingsView.vue"),
      children: [
        { path: "accounts", component: () => import("./views/settings/AccountsSection.vue") },
        { path: "appearance", component: () => import("./views/settings/AppearanceSection.vue") },
        { path: "behavior", component: () => import("./views/settings/BehaviorSection.vue") },
        { path: "audio", component: () => import("./views/settings/AudioSection.vue") },
        { path: "ringtones", component: () => import("./views/settings/RingtonesSection.vue") },
        { path: "forwarding", component: () => import("./views/settings/ForwardingSection.vue") },
        { path: "network", component: () => import("./views/settings/NetworkSection.vue") },
        { path: "contactsSync", component: () => import("./views/settings/ContactsSyncSection.vue") },
        { path: "advanced", component: () => import("./views/settings/AdvancedSection.vue") },
      ],
    },
  ],
});
