const next=s=>Number((BigInt(s)*1103515245n+12345n)%2147483648n);
function solve(seed){const N=250000,walls=new Array(N);let s=seed;for(let i=0;i<N;i++){s=next(s);walls[i]=(s>>>16)%100<28;}walls[0]=false;walls[N-1]=false;
const heap=[];const up=i=>{while(i>0){const p=(i-1)>>1;if(heap[p]<=heap[i])break;[heap[i],heap[p]]=[heap[p],heap[i]];i=p;}};
const down=i=>{for(;;){const n=heap.length,l=2*i+1,r=l+1;let m=l<n&&heap[l]<heap[i]?l:i;if(r<n&&heap[r]<heap[m])m=r;if(m===i)break;[heap[i],heap[m]]=[heap[m],heap[i]];i=m;}};
const est=c=>(499-c%500)+(499-Math.floor(c/500)),cost=new Array(N).fill(1e9),done=new Array(N).fill(false);let exp=0;cost[0]=0;heap.push(est(0)*1048576);
while(heap.length){const c=heap[0]%1048576;if(c===N-1)break;const last=heap.pop();if(heap.length){heap[0]=last;down(0);}if(done[c])continue;done[c]=true;exp++;const x=c%500,y=Math.floor(c/500),g=cost[c]+1;
const visit=(d,ok)=>{if(ok&&!walls[d]&&!done[d]&&g<cost[d]){cost[d]=g;heap.push((g+est(d))*1048576+d);up(heap.length-1);}};visit(c-1,x>0);visit(c+1,x<499);visit(c-500,y>0);visit(c+500,y<499);}
return `${cost[N-1]} ${exp}`;}
console.log(solve(1),solve(7),solve(11));
