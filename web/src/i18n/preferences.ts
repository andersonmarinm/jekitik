export type Language='pt-BR'|'en'|'es'
export const labels={
 'pt-BR':{name:'PT — Português',theme:'Tema',language:'Idioma',light:'Claro',dark:'Escuro',auto:'Automático',logout:'Encerrar sessão',saveError:'Não foi possível salvar o idioma.'},
 en:{name:'EN — English',theme:'Theme',language:'Language',light:'Light',dark:'Dark',auto:'Automatic',logout:'Sign out',saveError:'Could not save the language.'},
 es:{name:'ES — Español',theme:'Tema',language:'Idioma',light:'Claro',dark:'Oscuro',auto:'Automático',logout:'Cerrar sesión',saveError:'No se pudo guardar el idioma.'}
}
const valid=(s:string|null):s is Language=>s==='pt-BR'||s==='en'||s==='es'
export function detectLanguage():Language{
 for(const raw of [...(navigator.languages||[]),navigator.language]){
  const base=raw?.toLowerCase().split('-')[0]
  if(base==='pt')return 'pt-BR'
  if(base==='en'||base==='es')return base
 }
 return 'en'
}
const key=(user?:string)=>user?'jekitik-language-user:'+encodeURIComponent(user):'jekitik-language'
export function getLanguage(user?:string):Language{
 try{const personal=user?localStorage.getItem(key(user)):null
 if(personal==='auto')return detectLanguage()
 if(valid(personal))return personal
 const local=localStorage.getItem(key())
 if(local==='auto')return detectLanguage()
 if(valid(local))return local
 }catch{}
 return detectLanguage()
}
export function saveLanguage(value:Language|'auto',user?:string){
 try{localStorage.setItem(key(user),value);if(user)localStorage.setItem(key(),value)}catch{}
}
