import {readFileSync} from 'node:fs'
import assert from 'node:assert/strict'
const langs=['pt-BR','en','es']
const catalogs=langs.map(l=>JSON.parse(readFileSync(new URL('../src/i18n/locales/'+l+'.json',import.meta.url),'utf8')))
const keys=Object.keys(catalogs[0]).sort()
for(let i=0;i<langs.length;i++){
 assert.deepEqual(Object.keys(catalogs[i]).sort(),keys,langs[i]+' key parity')
 for(const k of keys)assert.ok(typeof catalogs[i][k]==='string'&&catalogs[i][k].trim(),langs[i]+': '+k)
}
console.log('i18n catalog parity:',keys.length,'keys per language; scope is partial, not full UI coverage')

// Test actual preference logic without network or geolocation.
const {detectLanguage,getLanguage,saveLanguage}=await import('../src/i18n/preferences.ts')
const storage=new Map()
Object.defineProperty(globalThis,'localStorage',{value:{getItem:k=>storage.get(k)??null,setItem:(k,v)=>storage.set(k,v)},configurable:true})
const browser=(languages,language=languages[0])=>Object.defineProperty(globalThis,'navigator',{value:{languages,language},configurable:true})
for(const [languages,expected] of [[['pt-PT'],'pt-BR'],[['pt-BR'],'pt-BR'],[['en-GB'],'en'],[['es-MX'],'es'],[['es-AR'],'es'],[['ja-JP','fr-FR'],'en'],[['fr-FR','es-ES'],'es']]){
 browser(languages);assert.equal(detectLanguage(),expected)
}
browser(['es-ES'])
assert.equal(getLanguage(),'es')
saveLanguage('pt-BR','alice')
saveLanguage('en','bob')
assert.equal(getLanguage('alice'),'pt-BR')
assert.equal(getLanguage('bob'),'en')
saveLanguage('auto','alice')
assert.equal(getLanguage('alice'),'es')
assert.equal(getLanguage('bob'),'en')
for(const key of keys){
 const placeholders=text=>[...text.matchAll(/\{([A-Za-z][A-Za-z0-9_]*)\}/g)].map(m=>m[1]).sort()
 for(const catalog of catalogs)assert.deepEqual(placeholders(catalog[key]),placeholders(catalogs[0][key]),key+' parameters')
}
console.log('i18n regional detection, fallback, preference isolation and interpolation parity: OK')

// Exercise the actual frontend translation module in Node using TypeScript.
// The Vite imports are resolved against the original source directory.
const {createRequire}=await import('node:module')
const require=createRequire(new URL('../src/i18n/index.ts',import.meta.url))
const ts=require('typescript')
const source=readFileSync(new URL('../src/i18n/index.ts',import.meta.url),'utf8')
const compiled=ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,esModuleInterop:true,target:ts.ScriptTarget.ES2022}}).outputText
const module={exports:{}}
new Function('require','module','exports',compiled)(require,module,module.exports)
const {localizeMessage,translateCount,apiErrorMessage}=module.exports
assert.equal(localizeMessage('en','Conexão TCP e autenticação'),'TCP connection and authentication')
assert.equal(localizeMessage('es','Fingerprint SSH divergente. Verifique por um canal confiável.'),'La huella SSH no coincide. Verifíquela por un canal de confianza.')
assert.equal(localizeMessage('en','RouterOS respondeu HTTP 503.'),'RouterOS returned HTTP 503.')
assert.equal(localizeMessage('es','Leitura obrigatória indisponível: Identidade.'),'Lectura obligatoria no disponible: Identidad.')
assert.equal(localizeMessage('en','fixture raw detail'),'fixture raw detail')
assert.equal(localizeMessage('en',apiErrorMessage({error:'Usuário ou senha inválidos.',code:'invalid_credentials'})),'Invalid username or password.')
assert.equal(translateCount('en','dns.queryCount.one','dns.queryCount.other',1),'1 query')
assert.equal(translateCount('en','dns.queryCount.one','dns.queryCount.other',1234),'1,234 queries')
console.log('i18n actual frontend diagnostic translation, code mapping and pluralization: OK')
