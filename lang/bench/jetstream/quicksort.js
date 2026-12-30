const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n);const N=1000000;const a=new Array(N);let s=42;for(let i=0;i<N;i++){s=next(s);a[i]=s;}
const sw=(a,i,j)=>{const t=a[i];a[i]=a[j];a[j]=t;};function qs(a,lo,hi){if(hi<=lo)return;const m=(lo+hi)>>1;sw(a,m,hi);const p=a[hi];let st=lo;for(let i=lo;i<hi;i++)if(a[i]<p){sw(a,i,st);st++;}sw(a,st,hi);qs(a,lo,st-1);qs(a,st+1,hi);}
function sift(a,i,n){for(;;){const l=2*i+1,r=l+1;let b=l<n&&a[i]<a[l]?l:i;if(r<n&&a[b]<a[r])b=r;if(b===i)return;sw(a,i,b);i=b;}}
const c=a.slice();qs(a,0,N-1);for(let i=N>>1;i>=0;i--)sift(c,i,N);for(let e=N-1;e>0;e--){sw(c,0,e);sift(c,0,e);}
const ck=a=>`${a[0]} ${a[500000]} ${a[999999]}`;console.log(`${ck(a)} | ${ck(c)}`);
