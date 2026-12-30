const N=20000,next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n);const g=Array.from({length:N},()=>[]);let s=7;
for(let i=0;i<120000;i++){const a=next(s),b=next(a);g[i%N].push([(a>>>8)%N,(b>>>8)%1000+1]);s=b;}
const best=new Array(N).fill(1e9);best[0]=0;const h=[];const push=(d,n)=>{h.push([d,n]);let i=h.length-1;while(i>0){const p=(i-1)>>1;if(h[p][0]<=h[i][0])break;[h[p],h[i]]=[h[i],h[p]];i=p;}};
const pop=()=>{const top=h[0],last=h.pop();if(h.length){h[0]=last;let i=0;for(;;){const l=2*i+1,r=l+1;let m=i;if(l<h.length&&h[l][0]<h[m][0])m=l;if(r<h.length&&h[r][0]<h[m][0])m=r;if(m===i)break;[h[i],h[m]]=[h[m],h[i]];i=m;}}return top;};
push(0,0);while(h.length){const[d,n]=pop();if(d>best[n])continue;for(const[t,w]of g[n])if(d+w<best[t]){best[t]=d+w;push(d+w,t);}}
console.log(`${best.reduce((t,d)=>d<1e9?t+d:t,0)} ${best[N-1]}`);
