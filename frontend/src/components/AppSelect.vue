<script setup lang="ts">
interface Option {
  label: string
  value: string | number | boolean
}

interface Props {
  modelValue?: string | number | boolean | null
  label?: string
  prop?: string
  placeholder?: string
  options?: Option[]
}

const props = withDefaults(defineProps<Props>(), {
  label: '',
  prop: '',
  placeholder: 'Select',
  options: () => [],
})

const emit = defineEmits<{
  'update:modelValue': [value: string | number | null]
}>()
</script>

<template>
  <el-form-item :label="label" :prop="prop">
    <el-select
      :model-value="modelValue"
      :placeholder="placeholder"
      size="small"
      style="width: 100%"
      @update:model-value="emit('update:modelValue', $event)"
      filterable
      clearable
    >
      <el-option
        v-for="opt in options"
        :key="opt.value"
        :label="opt.label"
        :value="opt.value"
      />
    </el-select>
  </el-form-item>
</template>