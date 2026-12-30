const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r;const N=50000,M=300000;
const adj=Array.from({length:N},()=>[]);let seed=23;for(let i=0;i<M;i++){const a=next(seed),b=next(a);adj[pick(a,N)].push(pick(b,N));seed=b;}
const seen=new Array(N).fill(-1),q=[0];seen[0]=0;for(let h=0;h<q.length;h++)for(const t of adj[q[h]])if(seen[t]<0){seen[t]=seen[q[h]]+1;q.push(t);}
let r=new Array(N).fill(1/N);for(let k=0;k<20;k++){const o=new Array(N).fill(0.15/N);for(let i=0;i<N;i++){const e=adj[i];if(!e.length)continue;const s=0.85*r[i]/e.length;for(const t of e)o[t]+=s;}r=o;}
console.log(`${q.length} ${q.reduce((t,n)=>t+seen[n],0)} ${r.reduce((a,b)=>Math.max(a,b),0).toFixed(9)} ${r.reduce((a,b)=>a+b,0).toFixed(6)}`);
