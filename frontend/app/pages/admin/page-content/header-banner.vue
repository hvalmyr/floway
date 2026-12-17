<script setup lang="ts">
import type { PageContent } from "~/types/api";

definePageMeta({ layout: "admin", middleware: "admin-auth" });

const colorKeys = ["header_banner_background", "header_banner_color"];
const { items, loading, error, savingKey, savedKey, fetchAll, save } = useAdminPageContent([
  "header_banner_enabled",
  "header_banner_text",
  ...colorKeys,
]);

await fetchAll();

async function submit(item: PageContent) {
  error.value = "";
  await save(item);
}
</script>

<template>
  <div>
    <NuxtLink to="/admin" class="text-sm text-[var(--color-primary)] hover:underline">
      ← К дашборду
    </NuxtLink>
    <h1 class="mt-2 text-2xl font-semibold">Плашка над шапкой</h1>

    <p v-if="loading" class="mt-6 text-[var(--color-text-muted)]">Загрузка…</p>
    <p v-if="error" role="alert" class="mt-6 text-red-600">{{ error }}</p>
    <div v-if="items.length" class="mt-6 flex flex-col gap-4">
      <form
        v-for="item in items"
        :key="item.key"
        class="rounded border border-gray-200 bg-white p-4"
        @submit.prevent="submit(item)"
      >
        <label :for="item.key" class="mb-2 block text-sm font-medium">{{ item.label }}</label>
        <fieldset :disabled="savingKey !== null" class="flex flex-wrap items-center gap-3">
          <select
            v-if="item.type === 'boolean'"
            :id="item.key"
            v-model="item.value"
            class="rounded border border-gray-300 px-3 py-2"
          >
            <option value="true">Показывать</option>
            <option value="false">Скрыть</option>
          </select>
          <input
            v-else
            :id="item.key"
            v-model="item.value"
            :type="colorKeys.includes(item.key) ? 'color' : 'text'"
            required
            :class="
              colorKeys.includes(item.key)
                ? 'h-10 w-16 cursor-pointer'
                : 'w-full rounded border border-gray-300 px-3 py-2'
            "
          />
          <button
            type="submit"
            class="rounded bg-[var(--color-primary)] px-4 py-2 text-sm text-white disabled:opacity-50"
          >
            {{ savingKey === item.key ? "Сохранение…" : "Сохранить" }}
          </button>
          <span v-if="savedKey === item.key" role="status" class="text-sm text-green-600">
            Сохранено
          </span>
        </fieldset>
      </form>
    </div>
  </div>
</template>
