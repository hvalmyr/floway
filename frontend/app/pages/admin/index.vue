<script setup lang="ts">
definePageMeta({ layout: "admin", middleware: "admin-auth" });

interface EditingGroup {
  title: string;
  links: { to: string; label: string }[];
}

const editingGroups: EditingGroup[] = [
  {
    title: "Учебная программа",
    links: [
      { to: "/admin/course-sections", label: "Курсы" },
      { to: "/admin/masterclasses", label: "Мастер-классы" },
      { to: "/admin/masterclass-categories", label: "Категории мастер-классов" },
      { to: "/admin/custom-styles", label: "Особые стили карточек" },
    ],
  },
  {
    title: "Компоненты",
    links: [
      { to: "/admin/page-content/header-banner", label: "Плашка над шапкой" },
      { to: "/admin/faq", label: "FAQ" },
      { to: "/admin/features", label: "Преимущества" },
      { to: "/admin/page-content/hero", label: "Hero-блок" },
      { to: "/admin/gallery-photos", label: "Фотокарусели (галерея и сертификаты)" },
      { to: "/admin/thank-you-page", label: "Страница благодарности" },
      { to: "/admin/page-content/apply-form-titles", label: "Заголовки формы заявки" },
      { to: "/admin/icons", label: "Библиотека иконок" },
      { to: "/admin/site-buttons", label: "Кнопки сайта" },
    ],
  },
  {
    title: "Главная",
    links: [
      { to: "/admin/page-content/home-sections", label: "Порядок и видимость секций" },
      { to: "/admin/page-content/home", label: "Пробное занятие" },
      { to: "/admin/teachers", label: "Преподаватели" },
      { to: "/admin/about-items", label: "О школе" },
      { to: "/admin/page-content/apply-form", label: "Форма заявки" },
      { to: "/admin/page-content/marquee", label: "Бегущая строка сертификатов" },
    ],
  },
  {
    title: "Информация",
    links: [
      { to: "/admin/page-content/info", label: "Контакты и реквизиты" },
      { to: "/admin/social-links", label: "Соцсети" },
      { to: "/admin/notification-emails", label: "Email для уведомлений о заявках" },
      { to: "/admin/gift-certificates", label: "Подарочные сертификаты" },
      { to: "/admin/page-content", label: "Все тексты сайта (полный список)" },
      { to: "/admin/content-export", label: "Экспорт / импорт" },
    ],
  },
];

const editingOpen = ref(false);
</script>

<template>
  <div>
    <h1 class="text-3xl font-semibold">Админ-панель</h1>

    <div class="mt-8 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <NuxtLink
        to="/admin/leads"
        class="rounded border border-gray-200 bg-white px-4 py-8 text-center text-lg font-medium hover:border-[var(--color-primary)]"
      >
        Заявки
      </NuxtLink>
      <NuxtLink
        to="/admin/clients"
        class="rounded border border-gray-200 bg-white px-4 py-8 text-center text-lg font-medium hover:border-[var(--color-primary)]"
      >
        Клиенты
      </NuxtLink>
      <button
        type="button"
        class="rounded border bg-white px-4 py-8 text-center text-lg font-medium hover:border-[var(--color-primary)]"
        :class="editingOpen ? 'border-[var(--color-primary)]' : 'border-gray-200'"
        @click="editingOpen = !editingOpen"
      >
        Редактирование
      </button>
      <NuxtLink
        to="/admin/blog-posts"
        class="rounded border border-gray-200 bg-white px-4 py-8 text-center text-lg font-medium hover:border-[var(--color-primary)]"
      >
        Блог
      </NuxtLink>
    </div>

    <div v-if="editingOpen" class="mt-8 grid grid-cols-1 gap-4 sm:grid-cols-2">
      <div
        v-for="group in editingGroups"
        :key="group.title"
        class="rounded border border-gray-200 bg-white p-4"
      >
        <p class="mb-3 font-semibold">{{ group.title }}</p>
        <div class="flex flex-col gap-2">
          <NuxtLink
            v-for="link in group.links"
            :key="link.to"
            :to="link.to"
            class="text-sm text-[var(--color-primary)] hover:underline"
          >
            {{ link.label }}
          </NuxtLink>
        </div>
      </div>
    </div>
  </div>
</template>
