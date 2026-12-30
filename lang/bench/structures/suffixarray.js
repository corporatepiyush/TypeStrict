const S=["ka","ro","mi","ta","nu","shi","lo","ve","da","zu","pre","an","ter","ing","o","s"];
const spell=n=>n<16?S[n&15]:spell((n>>4)-1)+S[n&15];const word=i=>spell((i*7919)%60013);const mix=(h,v)=>(h*131+v)%1000000007;
const w=[];for(let i=0;i<3000;i++)w.push(word(i));const t=w.join(" "),n=t.length;const o=[...Array(n).keys()].sort((a,b)=>{const x=t.slice(a),y=t.slice(b);return x<y?-1:x>y?1:0;});
const occ=p=>{let c=0,i=t.indexOf(p);while(i>=0){c++;i=t.indexOf(p,i+1);}return c;};console.log(`${n} ${o.slice(0,2000).reduce(mix,0)} ${["ka","karo","shita","preter","zzzz","o s","ing "].map(occ).join(" ")}`);
