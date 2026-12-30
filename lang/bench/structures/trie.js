const S=["ka","ro","mi","ta","nu","shi","lo","ve","da","zu","pre","an","ter","ing","o","s"];
const spell=n=>n<16?S[n&15]:spell((n>>4)-1)+S[n&15];const word=i=>spell((i*7919)%60013);const mix=(h,v)=>(h*131+v)%1000000007;
const m=new Map();for(let i=0;i<40000;i++){const w=word(i);m.set(w,(m.get(w)||0)+1);}let hits=0;for(let i=0;i<80000;i++)if(m.has(word(i)))hits++;
const count=p=>{let t=0;for(const[w,n]of m)if(w.startsWith(p))t+=n;return t;};console.log(`${hits} ${["ka","karo","shi","preter","zzz","o","s","anan"].map(count).join(" ")}`);
