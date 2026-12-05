import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { initializeApp } from 'firebase/app'

import Toast, { POSITION } from 'vue-toastification'
import 'vue-toastification/dist/index.css'

import VueFroala from 'vue-froala-wysiwyg'
import 'froala-editor/js/plugins.pkgd.min.js'
import 'froala-editor/css/froala_editor.pkgd.min.css'
import 'froala-editor/css/froala_style.min.css'

import App from './App.vue'
import router from './router'

import './styles/main.css'

import { library } from '@fortawesome/fontawesome-svg-core'
import { FontAwesomeIcon } from '@fortawesome/vue-fontawesome'
import { faBars, faPencil, faXmark, faCaretDown, faTriangleExclamation } from '@fortawesome/free-solid-svg-icons'
library.add(faCaretDown, faBars, faPencil, faXmark, faTriangleExclamation)

initializeApp({
  apiKey: import.meta.env.VITE_FIREBASE_API_KEY,
  authDomain: import.meta.env.VITE_FIREBASE_AUTH_DOMAIN,
  projectId: import.meta.env.VITE_FIREBASE_PROJECT_ID,
  storageBucket: import.meta.env.VITE_FIREBASE_STORAGE_BUCKET,
  messagingSenderId: import.meta.env.VITE_FIREBASE_MESSAGING_SENDER_ID,
  appId: import.meta.env.VITE_FIREBASE_APP_ID,
  measurementId: import.meta.env.VITE_FIREBASE_MEASUREMENT_ID,
})
const app = createApp(App)
app.use(createPinia())
app.use(router)
app.use(VueFroala)
app.use(Toast, {
  position: POSITION.TOP_CENTER,
  timeout: 5000,
  hideProgressBar: true,
  toastClassName: 'custom-toast-class',
})
app.component('FAIcon', FontAwesomeIcon)
app.mount('#app')
