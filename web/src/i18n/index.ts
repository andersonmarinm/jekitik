import {createContext,useContext} from 'react'
import pt from './locales/pt-BR.json'
import en from './locales/en.json'
import es from './locales/es.json'
import type { Language } from './preferences'
const catalogs:Record<Language,typeof pt>={'pt-BR':pt,en,es}
export type TranslationKey=keyof typeof pt
export function translate(language:Language,key:TranslationKey,params:Record<string,string|number>={}):string{
 const text=catalogs[language][key]??en[key]??key
 return text.replace(/\{([a-zA-Z][a-zA-Z0-9_]*)\}/g,(token,name)=>Object.hasOwn(params,name)?String(params[name]):token)
}
const knownAPICodes=new Map(Object.keys(pt).filter(k=>k.startsWith('api.')||k.startsWith('diagnostic.')||k.startsWith('release.')||k.startsWith('access.risk')||k==='access.rollbackDetail').map(k=>[pt[k as TranslationKey],k as TranslationKey]))
export function apiErrorMessage(data:{error?:unknown;code?:unknown}):string{
 const key=typeof data.code==='string'?'api.'+data.code:''
 if(key&&Object.hasOwn(pt,key))return key
 return typeof data.error==='string'&&data.error?data.error:'common.communicationError'
}
// Translate stable codes at render time, including errors retained during a
// language change. Raw unknown diagnostic details remain visible, not invented.
export function localizeMessage(language:Language,value:string|undefined):string{
 if(!value)return ''
 const raw=value.startsWith('Error: ')?value.slice(7):value
 if(Object.hasOwn(pt,raw))return translate(language,raw as TranslationKey)
 const key=knownAPICodes.get(raw)
 if(key)return translate(language,key)
 const status=/^RouterOS respondeu HTTP ([1-5][0-9]{2})\.$/.exec(raw)
 if(status)return translate(language,'diagnostic.http_status',{status:status[1]})
 const required=/^Leitura obrigatória indisponível: (.+)\.$/.exec(raw)
 if(required){const check=knownAPICodes.get(required[1]);if(check?.startsWith('diagnostic.'))return translate(language,'diagnostic.required_read',{check:translate(language,check)})}
 return value
}
export function translateCount(language:Language,one:TranslationKey,other:TranslationKey,count:number):string{
 const key=new Intl.PluralRules(language).select(count)==='one'?one:other
 return translate(language,key,{count:new Intl.NumberFormat(language).format(count)})
}

export const LanguageContext=createContext<Language>('en')
export function useTranslation(){
 const language=useContext(LanguageContext)
 return {language,t:(key:TranslationKey,params?:Record<string,string|number>)=>translate(language,key,params),message:(value:string|undefined)=>localizeMessage(language,value)}
}
