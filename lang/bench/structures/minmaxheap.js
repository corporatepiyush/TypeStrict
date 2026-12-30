const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r,mix=(h,v)=>(h*131+v)%1000000007;
const a=[];const lower=x=>{let lo=0,hi=a.length;while(lo<hi){const m=(lo+hi)>>1;a[m]<x?lo=m+1:hi=m;}return lo;};
let seed=8,seen=0;for(let i=0;i<200000;i++){seed=next(seed);const w=Math.floor(seed/8)%4;if(w<=1&&a.length){const v=w===0?a.shift():a.pop();seen=mix(seen,v);}else{const x=pick(seed,1000000);a.splice(lower(x),0,x);}}console.log(`${a.length} ${a[0]} ${a[a.length-1]} ${seen}`);
