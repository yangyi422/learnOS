import { createApp } from 'vue'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import './styles.css'
import './fonts.css'
import './workspace-theme.css'
import './glass-system.css'
import './motion/tokens.css'
import './styles/tilt-holo.css'
import App from './App.vue'
import router from './router'
import { vTiltHolo } from './directives/tiltHolo'
import { initializeTheme } from './theme'
import { initializeHomeAppearance } from './home-appearance'
import { initializeShell } from './shell'
// 主题层必须最后引入：SFC scoped 样式按模块求值顺序注入到 <head>，
// 放在 App 之后才能覆盖 AppShell / LoginView 的作用域样式。
import './theme.css'

initializeShell()
initializeTheme()
initializeHomeAppearance()

const app = createApp(App)
// 组件内异常由 App.vue 的 onErrorCaptured 兜底；这里只保证不静默丢失。
app.config.errorHandler = (error, _instance, info) => {
  console.error('[learnos] unhandled error', info, error)
}
app.use(router).use(ElementPlus)
app.directive('tilt-holo', vTiltHolo)
// Resolve the initial lazy route before showing links that can replace it.
void router.isReady()
  .catch(error => console.error('[learnos] initial navigation failed', error))
  .then(() => app.mount('#app'))
