<template>
  <div class="yaml-editor" :class="{ 'yaml-editor--focused': isFocused }">
    <Codemirror
      v-model="internalValue"
      :style="{ height: height }"
      :autofocus="autofocus"
      :indent-with-tab="true"
      :tab-size="2"
      :extensions="extensions"
      @focus="isFocused = true"
      @blur="isFocused = false"
    />
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { Codemirror } from 'vue-codemirror'
import { yaml } from '@codemirror/lang-yaml'
import { EditorView } from '@codemirror/view'

const props = defineProps({
  modelValue: {
    type: String,
    default: ''
  },
  height: {
    type: String,
    default: '100%'
  },
  placeholder: {
    type: String,
    default: ''
  },
  autofocus: {
    type: Boolean,
    default: false
  },
  readonly: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['update:modelValue'])

const isFocused = ref(false)
const internalValue = ref(props.modelValue)

// Watch for external changes
watch(() => props.modelValue, (newVal) => {
  if (newVal !== internalValue.value) {
    internalValue.value = newVal
  }
})

// Emit changes
watch(internalValue, (newVal) => {
  emit('update:modelValue', newVal)
})

// Custom theme matching the Apple-style UI
const customTheme = EditorView.theme({
  '&': {
    fontSize: '13px',
    fontFamily: '"SF Mono", "Fira Code", "JetBrains Mono", Menlo, Monaco, "Courier New", monospace',
    backgroundColor: '#FAFAFA',
    borderRadius: '12px',
    height: '100%'
  },
  '.cm-content': {
    padding: '16px',
    caretColor: '#007AFF'
  },
  '.cm-cursor': {
    borderLeftColor: '#007AFF'
  },
  '.cm-activeLine': {
    backgroundColor: 'rgba(0, 122, 255, 0.04)'
  },
  '.cm-activeLineGutter': {
    backgroundColor: 'rgba(0, 122, 255, 0.04)'
  },
  '.cm-gutters': {
    backgroundColor: '#F5F5F7',
    color: '#86868B',
    border: 'none',
    borderRadius: '12px 0 0 12px'
  },
  '.cm-lineNumbers .cm-gutterElement': {
    padding: '0 12px 0 8px',
    minWidth: '40px'
  },
  '&.cm-focused .cm-selectionBackground, ::selection': {
    backgroundColor: 'rgba(0, 122, 255, 0.15)'
  },
  '.cm-selectionBackground': {
    backgroundColor: 'rgba(0, 122, 255, 0.1)'
  },
  '.cm-scroller': {
    fontFamily: 'inherit',
    lineHeight: '1.6'
  },
  // Syntax highlighting
  '.cm-keyword': { color: '#AF52DE' },  // Purple
  '.cm-string': { color: '#FF3B30' },   // Red
  '.cm-number': { color: '#FF9500' },   // Orange  
  '.cm-comment': { color: '#8E8E93' },  // Gray
  '.cm-propertyName': { color: '#007AFF' }, // Blue
  '.cm-atom': { color: '#34C759' },     // Green
  '.cm-meta': { color: '#5856D6' },     // Indigo
  '.cm-bracket': { color: '#636366' },
  '.cm-tag': { color: '#007AFF' },
  '.cm-attribute': { color: '#FF9500' },
  '.cm-variableName': { color: '#007AFF' },
  '.cm-definition': { color: '#007AFF' },
  '.cm-literal': { color: '#FF9500' },
  '.cm-standard': { color: '#007AFF' },
}, { dark: false })

// Extensions
const extensions = computed(() => {
  const exts = [
    yaml(),
    customTheme,
    EditorView.lineWrapping
  ]
  
  if (props.readonly) {
    exts.push(EditorView.editable.of(false))
  }
  
  return exts
})
</script>

<style scoped>
.yaml-editor {
  border: 1px solid #E5E5EA;
  border-radius: 12px;
  overflow: hidden;
  background: #FAFAFA;
  transition: all 0.2s ease;
  height: 100%;
}

.yaml-editor:hover {
  border-color: #C7C7CC;
}

.yaml-editor--focused {
  border-color: #007AFF;
  box-shadow: 0 0 0 3px rgba(0, 122, 255, 0.1);
}

.yaml-editor :deep(.cm-editor) {
  height: 100%;
  outline: none;
}

.yaml-editor :deep(.cm-scroller) {
  overflow: auto;
}

/* Scrollbar styling */
.yaml-editor :deep(.cm-scroller::-webkit-scrollbar) {
  width: 8px;
  height: 8px;
}

.yaml-editor :deep(.cm-scroller::-webkit-scrollbar-track) {
  background: transparent;
}

.yaml-editor :deep(.cm-scroller::-webkit-scrollbar-thumb) {
  background: #C7C7CC;
  border-radius: 4px;
}

.yaml-editor :deep(.cm-scroller::-webkit-scrollbar-thumb:hover) {
  background: #8E8E93;
}
</style>
