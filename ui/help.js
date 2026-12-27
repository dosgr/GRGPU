'use strict';
const lang=document.getElementById('lang')
function applyHelp(greek){
 document.documentElement.lang=greek?'el':'en'
 document.querySelector('.en').hidden=greek
 document.querySelector('.el').hidden=!greek
 document.getElementById('title').textContent=greek?'Κέντρο βοήθειας':'Help Center'
 document.getElementById('lead').textContent=greek?'Αυτή η βοήθεια ακολουθεί τη γλώσσα του dashboard.':'This help follows the dashboard language.'
 lang.textContent=greek?'English':'Ελληνικά'
}
applyHelp(localStorage.lang?localStorage.lang==='el':navigator.language.startsWith('el'))
lang.onclick=()=>{
 const greek=document.documentElement.lang!=='el'
 localStorage.lang=greek?'el':'en'
 applyHelp(greek)
}
