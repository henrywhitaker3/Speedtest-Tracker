export default function useProvider(prov?: string) {
  let provider = prov
  if (!prov) {
    provider = useConfigStore().config?.provider ?? 'ookla-cli'
  }
  switch (provider) {
    case 'ookla-native':
      return {
        label: 'Ookla Native',
        url: 'https://github.com/showwin/speedtest-go'
      }
    case 'ookla-cli':
    default:
      return {
        label: 'Ookla CLI',
        url: 'https://www.speedtest.net/apps/cli'
      }
  }
}
