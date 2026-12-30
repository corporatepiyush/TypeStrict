const S=["ka","ro","mi","ta","nu","shi","lo","ve","da","zu","pre","an","ter","ing","o","s"];
const spell=n=>n<16?S[n&15]:spell((n>>4)-1)+S[n&15];const word=i=>spell((i*7919)%60013);const mix=(h,v)=>(h*131+v)%1000000007;
const ids=new Map(),names=[];let h=0;for(let i=0;i<200000;i++){const s=word((i*i)%20011);let id=ids.get(s);if(id===undefined){id=names.length;ids.set(s,id);names.push(s);}h=mix(h,id);}
console.log(`${names.length} ${h} ${names.reduce((t,s)=>mix(t,s.length),0)} ${names[100]}`);
