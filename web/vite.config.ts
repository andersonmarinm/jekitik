import {defineConfig} from 'vite'
import {readFileSync} from 'node:fs'
import {createHash} from 'node:crypto'
export default defineConfig({
 build:{outDir:'../internal/ui/dist',emptyOutDir:true,rolldownOptions:{output:{codeSplitting:{groups:[{name:'translations',test:'/src/i18n/locales/',includeDependenciesRecursively:false},{name:'vendor',test:'/node_modules/',includeDependenciesRecursively:true}]}}}},
 plugins:[{name:'jekitik-public-shell',generateBundle(_,bundle){
 const files=['/','/manifest.webmanifest',...['32','180','192','512','maskable'].map(n=>'/icons/jekitik-'+n+'.png'),...Object.keys(bundle).filter(n=>n.startsWith('assets/')).map(n=>'/'+n)]
 const template=readFileSync(new URL('./worker-template.txt',import.meta.url),'utf8')
 const id=createHash('sha256').update(template+JSON.stringify(files)).digest('hex').slice(0,16)
 this.emitFile({type:'asset',fileName:'sw.js',source:template.replace('__BUILD__',id).replace('__FILES__',JSON.stringify(files))})
 }}]
})
