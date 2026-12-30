const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n),pick=(s,r)=>Math.floor(s/256)%r,mix=(h,v)=>(h*131+v)%1000000007;
const iv=[];let seed=41;for(let i=0;i<30000;i++){const a=next(seed),b=next(a);const f=pick(a,1000000);iv.push([f,f+pick(b,200)]);seed=b;}
iv.sort((x,y)=>x[0]-y[0]);let reach=0;for(const[,e]of iv)reach=Math.max(reach,e);let h=0;
for(let i=0;i<=5000;i++){const from=(i*7919)%1000000,to=from+100;let c=0,s=0;let lo=0,hi=iv.length;while(lo<hi){const m=(lo+hi)>>1;iv[m][0]<from-200?lo=m+1:hi=m;}for(let j=lo;j<iv.length&&iv[j][0]<=to;j++)if(from<=iv[j][1]){c++;s+=iv[j][0];}if(i<5000)h=mix(mix(h,c),s%1000003);}
console.log(`true ${reach} ${h}`);
