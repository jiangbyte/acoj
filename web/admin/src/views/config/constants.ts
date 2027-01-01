/** 邮件通道；value 与后端 mail.mode 枚举一致。 */
export const mailModeOptions = [
  { label: 'stub', value: 'stub' },
  { label: 'smtp', value: 'smtp' },
]

/** 存储配置提供方与访问模式；value 与后端字符串枚举一致。 */
export const providerOptions = [
  { label: 'local', value: 'local' },
  { label: 's3', value: 's3' },
]

export const accessModeOptions = [
  { label: 'private', value: 'private' },
  { label: 'public', value: 'public' },
]
