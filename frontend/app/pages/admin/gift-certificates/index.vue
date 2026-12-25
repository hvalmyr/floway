<script setup lang="ts">
import {
  draftFromCertificate,
  formatDate,
  newDraft,
  type Certificate,
  type CertificateDraft,
  type EditorSpec,
} from "~/utils/certificateEditor";

definePageMeta({ layout: "admin", middleware: "admin-auth" });

const basePath = "/api/v1/gift-certificates";
const { items, loading, error, fetchAll, create, update, remove } =
  useAdminResource<Certificate>(basePath);
const api = useApiClient();
const config = useRuntimeConfig();

const spec = ref<EditorSpec>();
const editor = ref<{ initial: CertificateDraft; certificate?: Certificate }>();
const editorKey = ref(0);
const loadingEditor = ref(false);
const saving = ref(false);
const formError = ref("");
const pageError = ref("");
const message = ref("");

const labels = {
  amount: "Сумма",
  course: "Курс",
  masterclass: "Мастер-класс",
  any_masterclass: "Любой мастер-класс",
};
const statuses = { unpaid: "Не оплачено", paid: "Оплачено", completed: "Пройдено" };

await fetchAll();

function pdfUrl(id: number, preview = false) {
  return `${config.public.apiBase}${basePath}/${id}/pdf${preview ? "?preview=1" : ""}`;
}

async function openEditor(certificate?: Certificate) {
  if (editor.value && !window.confirm("Закрыть текущий редактор и открыть другой сертификат?")) {
    return;
  }
  loadingEditor.value = true;
  pageError.value = "";
  formError.value = "";
  message.value = "";
  try {
    spec.value ??= await api<EditorSpec>(basePath + "/editor-spec");
    editor.value = {
      initial: certificate ? draftFromCertificate(certificate) : newDraft(),
      certificate,
    };
    editorKey.value++;
    await nextTick();
    document.getElementById("certificate-editor")?.scrollIntoView({ behavior: "smooth" });
  } catch {
    pageError.value = "Не удалось открыть редактор. Попробуйте ещё раз.";
  } finally {
    loadingEditor.value = false;
  }
}

async function save(draft: CertificateDraft, download: boolean) {
  if (!editor.value || saving.value) return;
  saving.value = true;
  formError.value = "";
  const previous = editor.value.certificate;
  try {
    const payload = {
      ...draft,
      recipient: draft.recipient.trim(),
      value: draft.kind === "any_masterclass" ? "" : draft.value.trim(),
    };
    const result = previous ? await update(previous.id, payload) : await create(payload);
    try {
      sessionStorage.removeItem("floway-certificate-draft-" + (previous?.id ?? "new"));
    } catch {
      // Storage may be disabled; issuing the certificate is still successful.
    }
    editor.value = undefined;
    message.value = "Сертификат " + result.number + " сохранён.";
    if (download) {
      try {
        const blob = await api<Blob>(`${basePath}/${result.id}/pdf`, { responseType: "blob" });
        const url = URL.createObjectURL(blob);
        const link = document.createElement("a");
        link.href = url;
        link.download = `certificate-${result.number.replace("#", "")}.pdf`;
        document.body.append(link);
        link.click();
        link.remove();
        window.setTimeout(() => URL.revokeObjectURL(url), 30000);
      } catch {
        pageError.value = "Сертификат сохранён, но PDF не скачался. Скачайте его из списка.";
      }
    }
    await fetchAll();
  } catch {
    formError.value = "Не удалось сохранить сертификат. Проверьте поля и границы текста.";
  } finally {
    saving.value = false;
  }
}

async function onDelete(id: number) {
  if (!window.confirm("Удалить этот сертификат?")) return;
  pageError.value = "";
  try {
    await remove(id);
  } catch {
    pageError.value = "Не удалось удалить сертификат.";
  }
}
</script>

<template>
  <div>
    <NuxtLink to="/admin" class="text-sm text-[var(--color-primary)] hover:underline">
      ← К дашборду
    </NuxtLink>
    <div class="mt-2 flex flex-wrap items-center justify-between gap-3">
      <h1 class="text-2xl font-semibold">Подарочные сертификаты</h1>
      <button
        type="button"
        :disabled="loadingEditor || saving"
        class="rounded bg-[var(--color-primary)] px-4 py-3 text-white disabled:opacity-50"
        @click="openEditor()"
      >
        {{ loadingEditor ? "Загрузка…" : "+ Создать сертификат" }}
      </button>
    </div>
    <p class="mt-2 text-sm text-gray-600">
      Настройте сертификат визуально. Номер присваивается при выпуске; предварительный просмотр не
      создаёт запись.
    </p>
    <p v-if="message" class="mt-3 text-sm text-green-700" role="status">{{ message }}</p>
    <p v-if="pageError" class="mt-3 text-sm text-red-700" role="alert">{{ pageError }}</p>

    <div v-if="editor && spec" id="certificate-editor">
      <GiftCertificateEditor
        :key="editorKey"
        :initial="editor.initial"
        :certificate="editor.certificate"
        :spec="spec"
        :saving="saving"
        :error="formError"
        @save="save"
        @close="editor = undefined"
      />
    </div>

    <h2 class="mt-8 text-lg font-semibold">Выпущенные сертификаты</h2>
    <p v-if="loading" class="mt-3 text-gray-500">Загрузка…</p>
    <p v-else-if="error" class="mt-3 text-red-700">{{ error }}</p>
    <p v-else-if="!items.length" class="mt-3 text-gray-500">Пока ни одного сертификата.</p>
    <div v-else class="mt-3 grid gap-3 md:grid-cols-2 xl:grid-cols-3">
      <article
        v-for="item in items"
        :key="item.id"
        class="min-w-0 rounded-lg border border-gray-200 bg-white p-4"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span class="font-semibold">{{ item.number }}</span>
          <span class="rounded bg-gray-100 px-2 py-1 text-xs">{{ statuses[item.status] }}</span>
        </div>
        <p class="mt-2 break-words font-medium">{{ item.recipient }}</p>
        <p class="mt-1 break-words text-sm">{{ labels[item.kind] }} · {{ item.value }}</p>
        <p class="mt-1 text-sm text-gray-500">{{ formatDate(item.issuedAt) }}</p>
        <div class="mt-4 flex flex-wrap items-center gap-3 text-sm">
          <button
            type="button"
            :disabled="loadingEditor || saving"
            class="rounded border px-3 py-2 text-[var(--color-primary)]"
            @click="openEditor(item)"
          >
            Редактировать
          </button>
          <a :href="pdfUrl(item.id)" target="_blank" rel="noopener" class="underline">PDF</a>
          <a :href="pdfUrl(item.id, true)" target="_blank" rel="noopener" class="underline"
            >Превью</a
          >
          <button
            type="button"
            class="ml-auto text-red-600"
            :disabled="saving"
            @click="onDelete(item.id)"
          >
            Удалить
          </button>
        </div>
      </article>
    </div>
  </div>
</template>
