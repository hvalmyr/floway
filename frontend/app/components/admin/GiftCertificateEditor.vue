<script setup lang="ts">
import {
  blockLabels,
  cloneDraft,
  dateOffset,
  defaultLayout,
  previewLayout,
  type BlockKey,
  type BlockSettings,
  type Certificate,
  type CertificateDraft,
  type CertificateKind,
  type CertificateStatus,
  type EditorLayout,
  type EditorSpec,
} from "~/utils/certificateEditor";

const props = defineProps<{
  initial: CertificateDraft;
  certificate?: Certificate;
  spec: EditorSpec;
  saving: boolean;
  error: string;
}>();
const emit = defineEmits<{
  save: [draft: CertificateDraft, download: boolean];
  close: [];
}>();

const api = useApiClient();
const draft = ref(cloneDraft(props.initial));
const selected = ref<BlockKey>("recipient");
const zoom = ref(100);
const history = ref<CertificateDraft[]>([]);
const future = ref<CertificateDraft[]>([]);
const gesture = ref<CertificateDraft | null>(null);
const form = ref<HTMLFormElement>();
const field = ref<HTMLElement>();
const exact = ref<EditorLayout | null>(null);
const exactKey = ref("");
const checking = ref(false);
const checkError = ref(false);
const notice = ref("");
let timer: ReturnType<typeof setTimeout> | undefined;
let revision = 0;
const storageKey = "floway-certificate-draft-" + (props.certificate?.id ?? "new");

const kindOptions: { value: CertificateKind; label: string }[] = [
  { value: "amount", label: "Сумма" },
  { value: "course", label: "Курс" },
  { value: "masterclass", label: "Мастер-класс" },
  { value: "any_masterclass", label: "Любой мастер-класс" },
];
const statuses: { value: CertificateStatus; label: string }[] = [
  { value: "unpaid", label: "Не оплачено" },
  { value: "paid", label: "Оплачено" },
  { value: "completed", label: "Пройдено" },
];
const visibleKeys = computed<BlockKey[]>(() =>
  draft.value.kind === "any_masterclass"
    ? ["recipient", "kind", "date", "number"]
    : ["recipient", "kind", "value", "date", "number"],
);
const request = computed(() => ({
  ...draft.value,
  number: props.certificate?.number ?? "",
  value: draft.value.kind === "any_masterclass" ? "" : draft.value.value.trim(),
  recipient: draft.value.recipient.trim(),
}));
const key = computed(() => JSON.stringify(request.value));
const local = computed(() =>
  previewLayout(props.spec, draft.value, props.certificate?.number ?? ""),
);
const preview = computed(() =>
  exact.value &&
  exactKey.value === key.value &&
  draft.value.recipient.trim() &&
  (draft.value.kind === "any_masterclass" || draft.value.value.trim())
    ? exact.value
    : local.value,
);
const active = computed(() => draft.value.layout[selected.value]);
const valid = computed(
  () =>
    Boolean(draft.value.recipient.trim()) &&
    (draft.value.kind === "any_masterclass" || Boolean(draft.value.value.trim())) &&
    Boolean(draft.value.issuedAt) &&
    !preview.value.overflow,
);
const dirty = computed(() => JSON.stringify(draft.value) !== JSON.stringify(props.initial));
const minDate = computed(() => {
  const minimum = dateOffset(-30);
  const existing = props.certificate?.issuedAt.slice(0, 10);
  return existing && existing < minimum ? existing : minimum;
});
const maxDate = computed(() => {
  const maximum = dateOffset(365);
  const existing = props.certificate?.issuedAt.slice(0, 10);
  return existing && existing > maximum ? existing : maximum;
});

function remember() {
  history.value = [...history.value.slice(-49), cloneDraft(draft.value)];
  future.value = [];
}

function change<K extends keyof CertificateDraft>(name: K, value: CertificateDraft[K]) {
  if (draft.value[name] === value) return;
  remember();
  draft.value[name] = value;
  if (!visibleKeys.value.includes(selected.value)) selected.value = "kind";
}

function setBlock(key: BlockKey, settings: BlockSettings) {
  if (!gesture.value) remember();
  draft.value.layout[key] = settings;
}

function beginGesture() {
  if (!gesture.value) gesture.value = cloneDraft(draft.value);
}

function endGesture() {
  if (!gesture.value) return;
  if (JSON.stringify(gesture.value) !== JSON.stringify(draft.value)) {
    history.value = [...history.value.slice(-49), gesture.value];
    future.value = [];
  }
  gesture.value = null;
}

function undo() {
  const previous = history.value.pop();
  if (!previous) return;
  future.value.push(cloneDraft(draft.value));
  draft.value = previous;
  if (!visibleKeys.value.includes(selected.value)) selected.value = "recipient";
}

function redo() {
  const next = future.value.pop();
  if (!next) return;
  history.value.push(cloneDraft(draft.value));
  draft.value = next;
  if (!visibleKeys.value.includes(selected.value)) selected.value = "recipient";
}

function scale(value: number) {
  setBlock(selected.value, { ...active.value, scale: Math.max(40, Math.min(150, value)) });
}

function resetBlock() {
  setBlock(selected.value, { ...props.spec.default[selected.value] });
}

function resetAll() {
  remember();
  draft.value.layout = defaultLayout();
}

function saveDraft() {
  try {
    sessionStorage.setItem(storageKey, JSON.stringify(draft.value));
    notice.value = "Черновик сохранён в этой вкладке.";
  } catch {
    notice.value = "Не удалось сохранить черновик.";
  }
}

function restoreDraft() {
  try {
    const stored = sessionStorage.getItem(storageKey);
    if (!stored) return;
    const candidate = JSON.parse(stored) as CertificateDraft;
    if (
      candidate.layout?.version === 1 &&
      kindOptions.some((kind) => kind.value === candidate.kind) &&
      window.confirm("Восстановить сохранённый черновик?")
    ) {
      remember();
      draft.value = candidate;
    }
  } catch {
    notice.value = "Не удалось восстановить черновик.";
  }
}

function selectBlock(key: BlockKey, focus = false) {
  selected.value = key;
  if (focus) {
    void nextTick(() =>
      field.value?.querySelector<HTMLElement>("input, textarea, select")?.focus(),
    );
  }
}

async function verify() {
  const id = ++revision;
  const snapshot = key.value;
  checking.value = true;
  checkError.value = false;
  try {
    const response = await api<EditorLayout>("/api/v1/gift-certificates/editor-layout", {
      method: "POST",
      body: JSON.parse(snapshot),
    });
    if (revision !== id || key.value !== snapshot) return;
    exact.value = response;
    exactKey.value = snapshot;
  } catch {
    if (revision === id) checkError.value = true;
  } finally {
    if (revision === id) checking.value = false;
  }
}

watch(
  key,
  () => {
    revision++;
    checking.value = true;
    if (timer) clearTimeout(timer);
    timer = setTimeout(() => void verify(), 180);
  },
  { immediate: true },
);

onMounted(restoreDraft);
onBeforeUnmount(() => {
  revision++;
  if (timer) clearTimeout(timer);
});

function close() {
  if (!dirty.value || window.confirm("Закрыть редактор? Несохранённые изменения будут потеряны.")) {
    emit("close");
  }
}

async function submit(download: boolean) {
  if (!form.value?.reportValidity() || !valid.value || props.saving) return;
  if (timer) clearTimeout(timer);
  await verify();
  if (checkError.value || exactKey.value !== key.value || exact.value?.overflow) {
    notice.value = "Не удалось подтвердить макет. Проверьте текст и повторите попытку.";
    return;
  }
  emit("save", cloneDraft(draft.value), download);
}

function onKeyboard(event: KeyboardEvent) {
  if (event.target instanceof HTMLElement && event.target.matches("input, textarea, select"))
    return;
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "z") {
    event.preventDefault();
    if (event.shiftKey) redo();
    else undo();
  }
}
</script>

<template>
  <section class="mt-4 rounded-lg border border-gray-200 bg-white p-3 sm:p-5" @keydown="onKeyboard">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
      <h2 class="text-xl font-semibold">
        {{ certificate ? "Редактирование " + certificate.number : "Новый сертификат" }}
      </h2>
      <button type="button" class="rounded border px-3 py-2" :disabled="saving" @click="close">
        Закрыть
      </button>
    </div>
    <p
      v-if="certificate && certificate.layout?.version !== 1"
      class="mb-3 rounded bg-amber-50 p-3 text-sm text-amber-900"
    >
      Это сертификат старого формата. До сохранения его PDF не изменится. При сохранении будет
      применён новый макет с независимыми блоками; номер останется прежним.
    </p>
    <div class="grid min-w-0 gap-4 lg:grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)]">
      <div class="min-w-0 self-start lg:sticky lg:top-4">
        <div class="mb-2 flex flex-wrap items-center gap-2 text-sm">
          <button
            type="button"
            class="rounded border px-3 py-2"
            :disabled="!history.length"
            @click="undo"
          >
            ↶ Отмена
          </button>
          <button
            type="button"
            class="rounded border px-3 py-2"
            :disabled="!future.length"
            @click="redo"
          >
            ↷ Повтор
          </button>
          <label class="ml-auto flex items-center gap-2">
            Вид
            <select v-model.number="zoom" class="rounded border p-2">
              <option :value="100">Вписать</option>
              <option :value="150">150%</option>
              <option :value="200">200%</option>
            </select>
          </label>
        </div>
        <GiftCertificatePreview
          :spec="spec"
          :preview="preview"
          :layout="draft.layout"
          :selected="selected"
          :zoom="zoom"
          @select="selectBlock"
          @edit="selectBlock($event, true)"
          @change="setBlock"
          @gesture-start="beginGesture"
          @gesture-end="endGesture"
        />
        <p class="mt-2 text-xs text-gray-600">
          Нажмите на текст, чтобы выбрать его. Перемещайте блок внутри пунктирной области; потяните
          синий угол для изменения размера. Увеличение вида не влияет на PDF.
        </p>
        <p v-if="preview.overflow" role="alert" class="mt-2 text-sm text-red-700">
          Текст не помещается. Сократите его или измените переносы.
        </p>
        <p v-else-if="checkError" role="status" class="mt-2 text-sm text-amber-800">
          Серверная проверка недоступна. Предпросмотр предварительный.
        </p>
        <p v-else class="mt-2 text-xs text-gray-500" role="status">
          {{ checking ? "Проверка точного макета…" : "Макет проверен сервером" }}
        </p>
      </div>
      <form ref="form" class="min-w-0 space-y-4" @submit.prevent="submit(true)">
        <fieldset :disabled="saving" class="min-w-0 space-y-4">
          <legend class="mb-2 font-semibold">Данные сертификата</legend>
          <label class="block text-sm">
            Получатель
            <textarea
              :value="draft.recipient"
              required
              maxlength="200"
              rows="2"
              placeholder="Имя получателя"
              class="mt-1 block w-full rounded border p-2"
              @focus="selected = 'recipient'"
              @input="change('recipient', ($event.target as HTMLTextAreaElement).value)"
            />
          </label>
          <label class="block text-sm">
            Тип
            <select
              :value="draft.kind"
              class="mt-1 block w-full rounded border p-2"
              @focus="selected = 'kind'"
              @change="
                change('kind', ($event.target as HTMLSelectElement).value as CertificateKind)
              "
            >
              <option v-for="option in kindOptions" :key="option.value" :value="option.value">
                {{ option.label }}
              </option>
            </select>
          </label>
          <label v-if="draft.kind !== 'any_masterclass'" class="block text-sm">
            Название курса, мастер-класса или сумма
            <textarea
              :value="draft.value"
              required
              maxlength="300"
              rows="2"
              class="mt-1 block w-full rounded border p-2"
              @focus="selected = 'value'"
              @input="change('value', ($event.target as HTMLTextAreaElement).value)"
            />
          </label>
          <div class="grid gap-3 sm:grid-cols-2">
            <label class="block min-w-0 text-sm">
              Дата выдачи
              <input
                :value="draft.issuedAt"
                type="date"
                required
                :min="minDate"
                :max="maxDate"
                class="mt-1 block w-full rounded border p-2"
                @focus="selected = 'date'"
                @input="change('issuedAt', ($event.target as HTMLInputElement).value)"
              />
            </label>
            <label class="block text-sm">
              Статус
              <select
                :value="draft.status"
                class="mt-1 block w-full rounded border p-2"
                @change="
                  change('status', ($event.target as HTMLSelectElement).value as CertificateStatus)
                "
              >
                <option v-for="option in statuses" :key="option.value" :value="option.value">
                  {{ option.label }}
                </option>
              </select>
            </label>
          </div>
          <div ref="field" class="space-y-3 rounded-lg border p-3">
            <h3 class="font-semibold">Настройки выбранного текста</h3>
            <div class="flex flex-wrap gap-2">
              <button
                v-for="block in visibleKeys"
                :key="block"
                type="button"
                class="rounded border px-3 py-2 text-sm"
                :class="selected === block ? 'border-blue-600 bg-blue-50 text-blue-800' : ''"
                :aria-pressed="selected === block"
                @click="selectBlock(block)"
              >
                {{ blockLabels[block] }}
              </button>
            </div>
            <label class="block text-sm font-medium">Размер: {{ blockLabels[selected] }}</label>
            <div class="flex items-center gap-3">
              <button
                type="button"
                class="h-11 w-11 rounded border text-xl"
                @click="scale(active.scale - 5)"
              >
                −
              </button>
              <input
                :value="active.scale"
                type="range"
                min="40"
                max="150"
                step="1"
                class="min-w-0 flex-1"
                :aria-label="'Размер: ' + blockLabels[selected]"
                @pointerdown="beginGesture"
                @pointerup="endGesture"
                @pointercancel="endGesture"
                @change="endGesture"
                @input="scale(Number(($event.target as HTMLInputElement).value))"
              />
              <button
                type="button"
                class="h-11 w-11 rounded border text-xl"
                @click="scale(active.scale + 5)"
              >
                +
              </button>
            </div>
            <p class="text-xs text-gray-500">
              Автоподбор не позволяет тексту выходить из своей области. Соседние блоки не меняются.
            </p>
            <div class="flex flex-wrap gap-2">
              <button
                v-for="(x, i) in [0, 500, 1000]"
                :key="x"
                type="button"
                class="rounded border px-3 py-2 text-sm"
                :aria-pressed="active.x === x"
                @click="setBlock(selected, { ...active, x })"
              >
                {{ ["Слева", "По центру", "Справа"][i] }}
              </button>
            </div>
            <div class="flex flex-wrap gap-2">
              <button type="button" class="rounded border px-3 py-2 text-sm" @click="resetBlock">
                Сбросить блок
              </button>
              <button type="button" class="rounded border px-3 py-2 text-sm" @click="resetAll">
                Сбросить весь макет
              </button>
            </div>
          </div>
        </fieldset>
        <p v-if="notice" role="status" class="text-sm text-gray-700">{{ notice }}</p>
        <p v-if="error" role="alert" class="text-sm text-red-700">{{ error }}</p>
        <div class="sticky bottom-0 z-10 flex flex-wrap gap-2 border-t bg-white py-3">
          <button
            type="submit"
            :disabled="saving || !valid || checking"
            class="rounded bg-[var(--color-primary)] px-4 py-3 text-white disabled:opacity-50"
          >
            {{
              saving
                ? "Сохранение…"
                : certificate
                  ? "Сохранить и скачать PDF"
                  : "Выпустить и скачать PDF"
            }}
          </button>
          <button
            type="button"
            :disabled="saving || !valid || checking"
            class="rounded border px-4 py-3 disabled:opacity-50"
            @click="submit(false)"
          >
            {{ certificate ? "Сохранить" : "Выпустить" }}
          </button>
          <button
            type="button"
            :disabled="saving"
            class="rounded border px-4 py-3"
            @click="saveDraft"
          >
            Сохранить черновик
          </button>
        </div>
      </form>
    </div>
  </section>
</template>
