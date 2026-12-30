const item=i=>({t:'obj',f:[['id',{t:'num',v:i}],['name',{t:'str',v:`item ${i}`}],['tags',{t:'arr',i:[{t:'str',v:'a'},{t:'str',v:'b'},{t:'num',v:i*i}]}]]});
const doc=n=>({t:'arr',i:Array.from({length:n},(_,i)=>item(i))});
const write=j=>j.t==='num'?String(j.v):j.t==='str'?`"${j.v}"`:j.t==='arr'?`[${j.i.map(write).join(',')}]`:`{${j.f.map(([n,v])=>`"${n}":${write(v)}`).join(',')}}`;
function parse(s){const b=Buffer.from(s);let i=0;function val(){const c=b[i];if(c===34){let e=i+1;while(b[e]!==34)e++;const v=b.toString('utf8',i+1,e);i=e+1;return{t:'str',v};}
if(c===91){i++;const items=[];while(b[i]!==93){if(b[i]===44){i++;continue;}items.push(val());}i++;return{t:'arr',i:items};}
if(c===123){i++;const f=[];while(b[i]!==125){if(b[i]===44){i++;continue;}let e=i+1;while(b[e]!==34)e++;const n=b.toString('utf8',i+1,e);i=e+2;f.push([n,val()]);}i++;return{t:'obj',f};}
let v=0;while(b[i]>=48&&b[i]<=57){v=v*10+b[i]-48;i++;}return{t:'num',v};}return val();}
const total=j=>j.t==='num'?j.v:j.t==='str'?j.v.length:j.t==='arr'?j.i.reduce((t,x)=>t+total(x),0):j.f.reduce((t,[_,v])=>t+total(v),0);
let sum=0,len=0;for(let n=20;n>0;n--){const w=write(doc(2000));sum+=total(parse(w));len=w.length;}console.log(`${sum} ${len}`);
