const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r;const N=20000;
const f=Array.from({length:N},()=>[]),b=Array.from({length:N},()=>[]);let seed=19;for(let i=0;i<40000;i++){const s1=next(seed),s2=next(s1),a=pick(s1,19999),c=Math.min(a+1+pick(s2,500),19999);f[a].push(c);b[a].push(c);b[c].push(a);seed=s2;}
const seen=new Array(N).fill(-1),q=[0];seen[0]=0;for(let h=0;h<q.length;h++)for(const t of f[q[h]])if(seen[t]<0){seen[t]=seen[q[h]]+1;q.push(t);}
const s2=new Array(N).fill(false);let parts=0;for(let i=0;i<N;i++)if(!s2[i]){parts++;const st=[i];s2[i]=true;while(st.length){const x=st.pop();for(const y of b[x])if(!s2[y]){s2[y]=true;st.push(y);}}}
console.log(`${q.length} ${q.reduce((t,n)=>t+seen[n],0)} ${parts} ${N}`);
