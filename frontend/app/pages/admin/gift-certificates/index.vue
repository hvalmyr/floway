<script setup lang="ts">
definePageMeta({ layout: "admin", middleware: "admin-auth" });

type GiftCertificateKind = "amount" | "course" | "masterclass" | "any_masterclass";

type GiftCertificateStatus = "unpaid" | "paid" | "completed";

interface GiftCertificate {
  id: number;
  number: string;
  issuedAt: string;
  kind: GiftCertificateKind;
  value: string;
  recipient: string;
  status: GiftCertificateStatus;
  fontScale: number;
}

const kindOptions: { value: GiftCertificateKind; label: string; valuePlaceholder?: string }[] = [
  { value: "amount", label: "Сумма", valuePlaceholder: "5000 рублей" },
  { value: "course", label: "Курс", valuePlaceholder: "основы флористики" },
  { value: "masterclass", label: "Мастер-класс", valuePlaceholder: "раскидистый букет" },
  { value: "any_masterclass", label: "Любой мастер-класс" },
];
const kindLabels = Object.fromEntries(kindOptions.map((o) => [o.value, o.label])) as Record<
  GiftCertificateKind,
  string
>;

const statusOptions: { value: GiftCertificateStatus; label: string }[] = [
  { value: "unpaid", label: "Не оплачено" },
  { value: "paid", label: "Оплачено" },
  { value: "completed", label: "Пройдено" },
];

const basePath = "/api/v1/gift-certificates";
const { items, loading, error, fetchAll, create, update, remove } =
  useAdminResource<GiftCertificate>(basePath);
const api = useApiClient();

const config = useRuntimeConfig();
function pdfUrl(id: number, preview = false) {
  return `${config.public.apiBase}${basePath}/${id}/pdf${preview ? "?preview=1" : ""}`;
}

const kind = ref<GiftCertificateKind>("amount");
const value = ref("");
const recipient = ref("");
const status = ref<GiftCertificateStatus>("unpaid");
const fontScale = ref(100);
const previewing = ref(false);
const certificateForm = ref<HTMLFormElement>();
const updating = ref<number | null>(null);
const settingsError = ref("");
// "" means today — the backend fills it in. Bounds mirror the service's
// issueDateMaxPastDays/issueDateMaxFutureDays.
const issuedAt = ref("");
function isoDateOffset(days: number) {
  const d = new Date();
  d.setDate(d.getDate() + days);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}
const issuedAtMin = isoDateOffset(-30);
const issuedAtMax = isoDateOffset(365);
const saving = ref(false);
const formError = ref("");

const selectedKind = computed(() => kindOptions.find((o) => o.value === kind.value));

await fetchAll();

function formPayload() {
  return {
    kind: kind.value,
    value: kind.value === "any_masterclass" ? "" : value.value.trim(),
    recipient: recipient.value.trim(),
    issuedAt: issuedAt.value,
    status: status.value,
    fontScale: fontScale.value,
  };
}

async function downloadPreview() {
  if (!certificateForm.value?.reportValidity()) return;
  formError.value = "";
  previewing.value = true;
  try {
    const blob = await api<Blob>(`${basePath}/preview`, {
      method: "POST",
      body: formPayload(),
      responseType: "blob",
    });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = "certificate-preview.pdf";
    link.click();
    window.setTimeout(() => URL.revokeObjectURL(url), 1000);
  } catch {
    formError.value = "Не удалось скачать превью. Проверьте поля и попробуйте снова.";
  } finally {
    previewing.value = false;
  }
}

async function saveSettings(id: number, event: SubmitEvent) {
  const data = new FormData(event.currentTarget as HTMLFormElement);
  settingsError.value = "";
  updating.value = id;
  try {
    await update(id, {
      status: data.get("status") as GiftCertificateStatus,
      fontScale: Number(data.get("fontScale")),
    });
  } catch {
    settingsError.value = "Не удалось сохранить настройки сертификата.";
  } finally {
    updating.value = null;
  }
}

async function onSubmit() {
  formError.value = "";
  saving.value = true;
  try {
    await create(formPayload());
    value.value = "";
    recipient.value = "";
    issuedAt.value = "";
    status.value = "unpaid";
    fontScale.value = 100;
  } catch {
    formError.value = "Не удалось создать сертификат. Проверьте поля и попробуйте снова.";
  } finally {
    saving.value = false;
  }
}

async function onDelete(id: number) {
  if (!confirm("Удалить этот сертификат из списка?")) return;
  await remove(id);
}

function formatDate(iso: string) {
  return new Date(iso).toLocaleDateString("ru-RU");
}
</script>

<template>
  <div>
    <NuxtLink to="/admin" class="text-sm text-[var(--color-primary)] hover:underline"
      >← К дашборду</NuxtLink
    >
    <h1 class="mt-2 text-2xl font-semibold">Подарочные сертификаты</h1>
    <p class="mt-2 text-sm text-[var(--color-text-muted)]">
      Выпустите сертификат — номер проставится автоматически, дата выдачи по умолчанию сегодняшняя
      (можно выбрать другую, например день вручения). PDF в дизайне школы можно сразу скачать и
      отправить получателю.
    </p>

    <form
      ref="certificateForm"
      class="mt-6 flex flex-col gap-3 rounded border border-gray-200 bg-white p-4"
      @submit.prevent="onSubmit"
    >
      <div class="flex flex-col gap-3 sm:flex-row">
        <select v-model="kind" class="rounded border border-gray-300 px-3 py-2 sm:w-56">
          <option v-for="opt in kindOptions" :key="opt.value" :value="opt.value">
            {{ opt.label }}
          </option>
        </select>
        <input
          v-if="kind !== 'any_masterclass'"
          v-model="value"
          type="text"
          :placeholder="selectedKind?.valuePlaceholder"
          required
          class="flex-1 rounded border border-gray-300 px-3 py-2"
        />
        <input
          v-model="recipient"
          type="text"
          placeholder="Васильевой Василисе Васильевне"
          required
          class="flex-1 rounded border border-gray-300 px-3 py-2"
        />
        <input
          v-model="issuedAt"
          type="date"
          :min="issuedAtMin"
          :max="issuedAtMax"
          title="Дата выдачи (пусто — сегодня)"
          class="rounded border border-gray-300 px-3 py-2 sm:w-44"
        />
      </div>
      <div class="flex flex-wrap items-end gap-3">
        <label class="flex flex-col gap-1 text-sm">
          Статус
          <select v-model="status" class="rounded border border-gray-300 px-3 py-2">
            <option v-for="opt in statusOptions" :key="opt.value" :value="opt.value">
              {{ opt.label }}
            </option>
          </select>
        </label>
        <label class="flex flex-col gap-1 text-sm">
          Масштаб текста, %
          <input
            v-model.number="fontScale"
            type="number"
            min="70"
            max="100"
            required
            class="w-28 rounded border border-gray-300 px-3 py-2"
          />
        </label>
      </div>
      <div class="flex flex-wrap gap-3">
        <button
          type="submit"
          :disabled="saving || previewing"
          class="rounded bg-[var(--color-primary)] px-4 py-2 text-white disabled:opacity-50"
        >
          Выпустить сертификат
        </button>
        <button
          type="button"
          :disabled="saving || previewing"
          class="rounded border border-gray-300 px-4 py-2 disabled:opacity-50"
          @click="downloadPreview"
        >
          {{ previewing ? "Подготовка PDF…" : "Скачать превью" }}
        </button>
      </div>
    </form>
    <p v-if="formError" class="mt-2 text-sm text-red-600">{{ formError }}</p>

    <p v-if="loading" class="mt-6 text-[var(--color-text-muted)]">Загрузка…</p>
    <p v-else-if="error" class="mt-6 text-red-600">{{ error }}</p>
    <div v-else class="overflow-x-auto">
      <p v-if="settingsError" role="alert" class="mt-2 text-sm text-red-600">{{ settingsError }}</p>
      <table
        class="mt-6 w-full border-collapse overflow-hidden rounded border border-gray-200 bg-white text-sm"
      >
        <thead>
          <tr class="border-b border-gray-200 text-left">
            <th class="px-4 py-2">Номер</th>
            <th class="px-4 py-2">Дата</th>
            <th class="px-4 py-2">Тип</th>
            <th class="px-4 py-2">На что</th>
            <th class="px-4 py-2">Получатель</th>
            <th class="px-4 py-2">Статус и масштаб текста</th>
            <th class="px-4 py-2">Действия</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in items" :key="item.id" class="border-b border-gray-100 last:border-0">
            <td class="px-4 py-2">{{ item.number }}</td>
            <td class="px-4 py-2">{{ formatDate(item.issuedAt) }}</td>
            <td class="px-4 py-2">{{ kindLabels[item.kind] }}</td>
            <td class="px-4 py-2">{{ item.value }}</td>
            <td class="px-4 py-2">{{ item.recipient }}</td>
            <td class="px-4 py-2">
              <form
                class="flex flex-wrap items-center gap-2"
                @submit.prevent="saveSettings(item.id, $event)"
              >
                <select
                  name="status"
                  :value="item.status"
                  aria-label="Статус сертификата"
                  class="rounded border border-gray-300 px-2 py-1"
                >
                  <option v-for="opt in statusOptions" :key="opt.value" :value="opt.value">
                    {{ opt.label }}
                  </option>
                </select>
                <input
                  name="fontScale"
                  :value="item.fontScale"
                  type="number"
                  min="70"
                  max="100"
                  required
                  aria-label="Масштаб текста, %"
                  class="w-20 rounded border border-gray-300 px-2 py-1"
                />
                <button
                  type="submit"
                  :disabled="updating !== null"
                  class="text-[var(--color-primary)] hover:underline disabled:opacity-50"
                >
                  {{ updating === item.id ? "Сохранение…" : "Сохранить" }}
                </button>
              </form>
            </td>
            <td class="px-4 py-2 text-right whitespace-nowrap">
              <a
                :href="pdfUrl(item.id)"
                target="_blank"
                class="mr-4 text-[var(--color-primary)] hover:underline"
                >Скачать PDF</a
              >
              <a
                :href="pdfUrl(item.id, true)"
                target="_blank"
                class="mr-4 text-[var(--color-primary)] hover:underline"
                >Скачать превью</a
              >
              <button class="text-red-600 hover:underline" @click="onDelete(item.id)">
                Удалить
              </button>
            </td>
          </tr>
          <tr v-if="items.length === 0">
            <td colspan="7" class="px-4 py-6 text-center text-[var(--color-text-muted)]">
              Пока ни одного сертификата не выпущено
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
