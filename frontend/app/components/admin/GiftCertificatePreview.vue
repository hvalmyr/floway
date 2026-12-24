<script setup lang="ts">
import {
  blockLabels,
  moveBlock,
  type BlockKey,
  type BlockSettings,
  type EditorBlock,
  type EditorLayout,
  type EditorSpec,
  type CertificateLayout,
} from "~/utils/certificateEditor";

const props = defineProps<{
  spec: EditorSpec;
  preview: EditorLayout;
  layout: CertificateLayout;
  selected: BlockKey;
  zoom: number;
}>();
const emit = defineEmits<{
  select: [key: BlockKey];
  change: [key: BlockKey, value: BlockSettings];
  gestureStart: [];
  gestureEnd: [];
  edit: [key: BlockKey];
}>();

const svg = ref<SVGSVGElement>();
const drag = ref<{
  pointer: number;
  block: EditorBlock;
  start: BlockSettings;
  x: number;
  y: number;
  resize: boolean;
} | null>(null);

function point(event: PointerEvent) {
  const matrix = svg.value?.getScreenCTM();
  if (!matrix) return null;
  return new DOMPoint(event.clientX, event.clientY).matrixTransform(matrix.inverse());
}

function start(event: PointerEvent, block: EditorBlock, resize = false) {
  if (drag.value || event.button !== 0) return;
  const p = point(event);
  if (!p) return;
  emit("select", block.key);
  emit("gestureStart");
  drag.value = {
    pointer: event.pointerId,
    block,
    start: { ...props.layout[block.key] },
    x: p.x,
    y: p.y,
    resize,
  };
  svg.value?.setPointerCapture(event.pointerId);
}

function move(event: PointerEvent) {
  const d = drag.value;
  if (!d || d.pointer !== event.pointerId) return;
  const p = point(event);
  if (!p) return;
  if (d.resize) {
    const scale = Math.round(d.start.scale * (1 + (p.x - d.x) / Math.max(d.block.w, 120)));
    emit("change", d.block.key, { ...d.start, scale: Math.max(40, Math.min(150, scale)) });
  } else {
    emit("change", d.block.key, moveBlock(d.block, d.start, p.x - d.x, p.y - d.y));
  }
}

function end(event: PointerEvent) {
  if (drag.value?.pointer !== event.pointerId) return;
  drag.value = null;
  if (svg.value?.hasPointerCapture(event.pointerId)) {
    svg.value.releasePointerCapture(event.pointerId);
  }
  emit("gestureEnd");
}

function fontName(font: string) {
  return font === "SoyuzGrotesk" ? "CertificateDisplay" : "CertificateBody";
}
</script>

<template>
  <div class="overflow-auto rounded-lg bg-gray-100 p-2 sm:p-4">
    <div
      class="mx-auto max-w-[500px]"
      :style="zoom > 100 ? { width: zoom + '%', maxWidth: 'none' } : undefined"
    >
      <svg
        ref="svg"
        class="block h-auto w-full shadow-sm"
        :viewBox="`0 0 ${spec.width} ${spec.height}`"
        role="group"
        aria-label="Интерактивный предпросмотр сертификата"
        @pointermove="move"
        @pointerup="end"
        @pointercancel="end"
        @lostpointercapture="end"
      >
        <rect :width="spec.width" :height="spec.height" fill="#82B1CC" />
        <image
          href="/certificate/background.png"
          :width="spec.width"
          :height="spec.height"
        />
        <text
          v-for="(line, i) in spec.fixed"
          :key="i"
          :x="line.x"
          :y="line.y"
          :font-family="fontName(line.font)"
          :font-size="line.size"
          :textLength="line.width || undefined"
          lengthAdjust="spacingAndGlyphs"
          fill="#41342A"
          xml:space="preserve"
        >
          {{ line.text }}
        </text>
        <image
          v-for="qr in spec.qr"
          :key="qr.x"
          :href="qr.src"
          :x="qr.x"
          :y="qr.y"
          :width="qr.size"
          :height="qr.size"
        />
        <g v-for="block in preview.blocks" :key="block.key">
          <rect
            v-if="selected === block.key"
            :x="block.region.x"
            :y="block.region.y"
            :width="block.region.w"
            :height="block.region.h"
            fill="none"
            stroke="#2563eb"
            stroke-dasharray="9 7"
            stroke-width="2"
            vector-effect="non-scaling-stroke"
            pointer-events="none"
          />
          <text
            v-for="(line, i) in block.lines"
            :key="i"
            :x="line.x"
            :y="line.y"
            :font-family="fontName(line.font)"
            :font-size="line.size"
            :textLength="line.width || undefined"
            lengthAdjust="spacingAndGlyphs"
            fill="#41342A"
            xml:space="preserve"
            pointer-events="none"
          >
            {{ line.text }}
          </text>
          <rect
            :x="block.x"
            :y="block.y"
            :width="Math.max(block.w, 80)"
            :height="Math.max(block.h, 44)"
            :fill="selected === block.key ? '#2563eb12' : 'transparent'"
            :stroke="block.overflow ? '#dc2626' : selected === block.key ? '#2563eb' : 'none'"
            stroke-width="1.5"
            vector-effect="non-scaling-stroke"
            class="touch-none cursor-move"
            role="button"
            tabindex="0"
            :aria-label="blockLabels[block.key]"
            @pointerdown.stop="start($event, block)"
            @dblclick="emit('edit', block.key)"
            @keydown.enter.prevent="emit('select', block.key)"
            @keydown.space.prevent="emit('select', block.key)"
          />
          <rect
            v-if="selected === block.key"
            :x="block.x + Math.max(block.w, 80) - 24"
            :y="block.y + Math.max(block.h, 44) - 24"
            width="48"
            height="48"
            rx="5"
            fill="#2563eb"
            stroke="white"
            stroke-width="2"
            class="touch-none cursor-nwse-resize"
            @pointerdown.stop="start($event, block, true)"
          />
        </g>
      </svg>
    </div>
  </div>
</template>

<style>
@font-face {
  font-family: CertificateDisplay;
  src: url("/certificate/SoyuzGrotesk-Bold.ttf") format("truetype");
  font-display: swap;
}

@font-face {
  font-family: CertificateBody;
  src: url("/certificate/NonBureau-Medium.ttf") format("truetype");
  font-display: swap;
}
</style>
