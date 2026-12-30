const S=["ka","ro","mi","ta","nu","shi","lo","ve","da","zu","pre","an","ter","ing","o","s"];
const spell=n=>n<16?S[n&15]:spell((n>>4)-1)+S[n&15];const word=i=>spell((i*7919)%60013);const mix=(h,v)=>(h*131+v)%1000000007;
const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r;const idx=new Map();let seed=13;
for(let d=0;d<3000;d++)for(let l=40;l>0;l--){seed=next(seed);const n=Math.floor((pick(seed,2000)*pick(next(seed),100))/32);const w=word(n);let p=idx.get(w);if(!p)idx.set(w,p=[]);if(p[p.length-1]!==d)p.push(d);seed=next(seed);}
let posts=0;for(const p of idx.values())posts+=p.length;let h=0;for(let q=0;q<=3000;q++){const a=idx.get(word(q%300))||[],b=new Set(idx.get(word((q*7)%900))||[]);const f=a.filter(x=>b.has(x));if(q<3000)h=mix(mix(h,f.length),f.reduce(mix,0));}console.log(`${idx.size} ${posts} ${h}`);
