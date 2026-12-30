const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),mix=(h,v)=>(h*131+v)%1000000007;
const m=new Map();let seed=51;for(let i=0;i<60000;i++){seed=next(seed);const c=Math.floor(seed/256)%50000;const k=Math.floor(seed/16)%3===0?c*20011:c;if(Math.floor(seed/8)%4===0)m.delete(k);else m.set(k,i);}
let n=0,f=0;for(let i=0;i<50000;i++)n=mix(n,(m.has(i)?m.get(i):-1)+1);for(let i=0;i<50000;i++)f=mix(f,(m.has(i*20011)?m.get(i*20011):-1)+1);console.log(`${n} ${f}`);
