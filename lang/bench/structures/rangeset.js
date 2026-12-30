const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r;
const a=new Uint8Array(200000);let seed=31;for(let i=0;i<20000;i++){const x=next(seed),y=next(x);const f=pick(x,199000),t=f+pick(y,400)+1;a.fill(Math.floor(y/8)%3===0?0:1,f,t);seed=y;}
let runs=0,size=0;for(let i=0;i<a.length;i++){if(a[i]){size++;if(i===0||!a[i-1])runs++;}}let hits=0;for(let i=0;i<20000;i++)if(a[(i*11)%200000])hits++;console.log(`${runs} ${size} ${hits}`);
