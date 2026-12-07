import { createApp } from 'vue'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import './styles.css'
import './workspace-theme.css'
import './glass-system.css'
import './motion/tokens.css'
import App from './App.vue'
import router from './router'
import { initializeTheme } from './theme'
import { initializeHomeAppearance } from './home-appearance'
import { initializeShell } from './shell'
// 皮肤层必须最后引入：SFC scoped 样式按模块求值顺序注入到 <head>，
// 放在 App 之后才能覆盖 AppShell / LoginView 的作用域样式。
import './skin-theme.css'

initializeShell()
initializeTheme()
initializeHomeAppearance()
createApp(App).use(router).use(ElementPlus).mount('#app')
