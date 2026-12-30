const hash=(k,n)=>(Math.floor((k*2654435761)/256)%n+n)%n;
function create(n){return {b:Array.from({length:n},()=>[]),size:0};}
function put(t,k,v){const s=hash(k,t.b.length);const c=t.b[s];const e=c.find(x=>x.key===k);if(e)e.value=v;else{c.push({key:k,value:v});t.size++;}
if(t.b.length<t.size){const nb=Array.from({length:t.b.length*2},()=>[]);for(const c of t.b)for(const e of c)nb[hash(e.key,nb.length)].push(e);t.b=nb;}}
const t=create(16);for(let i=0;i<200000;i++)put(t,(i*7)%100003,i);
let f=0;for(let i=0;i<1000000;i++){const k=i%150000;const e=t.b[hash(k,t.b.length)].find(x=>x.key===k);f+=e?e.value:0;}
let w=0;for(const c of t.b)for(const e of c)w+=e.value;console.log(`${t.size} ${f} ${w}`);
