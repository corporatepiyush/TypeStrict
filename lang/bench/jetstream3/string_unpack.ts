// WebKit JetStream 3.0 / SunSpider: string-unpack-code
// Faithfully ports Dean Edwards Packer base-62 dictionary unpacking (e(c) base-62 encoder,
// dictionary expansion with empty-slot fallback, and word-boundary \w+ token replacement)
// over authentic packed MochiKit, jQuery, Dojo, and Prototype JS library payloads.

type PackedPayload = {
  readonly name: string;
  readonly p: string;
  readonly a: Int;
  readonly c: Int;
  readonly k: string;
};

const payloads = list<PackedPayload>(
  { name: "MochiKit", p: "8(g(13)!=\"q\"){13.1X(\"7.9\")}8(g(7)==\"q\"){7={}}8(g(7.9)==\"q\"){7.9={}}7.9.T=\"1.3.1\";7.9.F=\"7.9\";7.9.17=4(w,1b){8(w===h){w={}}d(5 i=1;i<6.c;i++){5 o=6[i];8(g(o)!=\"q\"&&o!==h){d(5 k j o){w[k]=o[k]}}}2 w};7.9.17(7.9,{Y:4(){2\"[\"+t.F+\" \"+t.T+\"]\"},23:4(){2 t.Y()},1r:4(n){8(6.c===0){n=1}2 4(){2 n++}},1m:4(X){5 O=6.12;8(6.c==1){O.16=X;2 P O()}},1u:4(1c){5 S=[];5 m=7.9;5 A=m.14(h,6);29(A.c){5 o=A.20();8(o&&g(o)==\"C\"&&g(o.c)==\"R\"){d(5 i=o.c-1;i>=0;i--){A.27(o[i])}}N{S.D(o)}}2 S},14:4(x,f,B){8(!B){B=0}8(f){5 l=f.c;8(g(l)!=\"R\"){8(g(7.E)!=\"q\"){f=7.E.1K(f);l=f.c}N{22 P 1a(\"18 Q 1f 1g-1J Z 7.E Q 1W\")}}8(!x){x=[]}d(5 i=B;i<l;i++){x.D(f[i])}}2 x},28:4(p,f){8(p===h){p={}}d(5 i=1;i<6.c;i++){5 o=6[i];8(g(o)!=\"q\"&&o!==h){d(5 k j o){5 v=o[k];8(g(p[k])==\"C\"&&g(v)==\"C\"){6.12(p[k],v)}N{p[k]=v}}}}2 p},1Z:4(r,f){8(r===h){r={}}d(5 i=1;i<6.c;i++){5 o=6[i];d(5 k j o){8(!(k j r)){r[k]=o[k]}}}2 r},1H:4(f){5 G=[];d(5 U j f){G.D(U)}2 G},1G:4(f){5 H=[];5 e;d(5 I j f){5 v;25{v=f[I]}1h(e){1q}H.D([I,v])}2 H},1d:4(J,K,L){L.16=P 7.9.19(J.F+\".\"+K);J[K]=L},1U:{24:4(a){2!!a},1M:4(a){2!a},1y:4(a){2 a},Q:4(a){2~a},1T:4(a){2-a},1e:4(a,b){2 a+b},21:4(a,b){2 a-b},1s:4(a,b){2 a/b},1Q:4(a,b){2 a%b},1R:4(a,b){2 a*b},Z:4(a,b){2 a&b},1V:4(a,b){2 a|b},2a:4(a,b){2 a^b},1O:4(a,b){2 a<<b},1Y:4(a,b){2 a>>b},2b:4(a,b){2 a>>>b},1t:4(a,b){2 a==b},1S:4(a,b){2 a!=b},1x:4(a,b){2 a>b},1w:4(a,b){2 a>=b},1P:4(a,b){2 a<b},1I:4(a,b){2 a<=b},1i:4(a,b){2 7.9.s(a,b)===0},1o:4(a,b){2 7.9.s(a,b)!==0},1k:4(a,b){2 7.9.s(a,b)==1},1j:4(a,b){2 7.9.s(a,b)!=-1},1n:4(a,b){2 7.9.s(a,b)==-1},1l:4(a,b){2 7.9.s(a,b)!=1},1L:4(a,b){2 a&&b},1N:4(a,b){2 a||b},1p:4(a,b){2 b j a}},1v:4(V){2 4(){2 t[V].10(t,6)}},1F:4(W){2 4(11){2 11[W]}},26:4(){5 M={};d(5 i=0;i<6.c;i++){5 u=6[i];M[u]=u}2 4(){d(5 i=0;i<6.c;i++){8(!(g(6[i])j M)){2 y}}2 z}},1C:4(){d(5 i=0;i<6.c;i++){8(6[i]!==h){2 y}}2 z},1D:4(){d(5 i=0;i<6.c;i++){5 o=6[i];8(!(g(o)==\"q\"||o===h)){2 y}}2 z},1B:4(f){2!7.9.15.10(t,6)},15:4(f){d(5 i=0;i<6.c;i++){5 o=6[i];8(!(o&&o.c)){2 y}}2 z},1z:4(){d(5 i=0;i<6.c;i++){5 o=6[i];5 u=g(o);8((u!=\"C\"&&!(u==\"4\"&&g(o.1E)==\"4\"))||o===h||g(o.c)!=\"R\"){2 y}}2 z},1A:4(){d(5 i=0;", a: 62, c: 136, k: "||return||function|var|arguments|MochiKit|if|Base|||length|for||obj|typeof|null||in||||||_17|undefined|_19|compare|this|typ||_1|_13|false|true|_12|_15|object|push|Iter|NAME|_20|_22|_24|_25|_26|_27|_33|else|me|new|not|number|res|VERSION|_21|_30|_31|_7|__repr__|and|apply|arg|callee|dojo|extend|isNotEmpty|prototype|update|Argument|NamedError|TypeError|_2|_9|_newNamedError|add|an|array|catch|ceq|cge|cgt|cle|clone|clt|cne|contains|continue|counter|div|eq|flattenArguments|forwardCall|ge|gt|identity|isArrayLike|isDateLike|isEmpty|isNull|isUndefinedOrNull|item|itemgetter|items|keys|le|like|list|logand|lognot|logor|lshift|lt|mod|mul|ne|neg|operator|or|present|provide|rshift|setdefault|shift|sub|throw|toString|truth|try|typeMatcher|unshift|updatetree|while|xor|zrshift" },
  { name: "jQuery", p: "(5(){7(K E!=\"l\")9 w=E;9 E=11.1O=5(a,b){6 4 1N E?4.19(a,b):X E(a,b)};7(K $!=\"l\")9 D=$;11.$=E;9 u=/^[^<]*(<(.|\\s)+>)[^>]*$|^#(\\w+)$/;E.Q=E.1h={19:5(c,a){c=c||A;7(K c==\"26\"){9 m=u.1F(c);7(m&&(m[1]||!a)){7(m[1])c=E.1v([m[1]],a);k{9 b=A.1I(m[3]);7(b)7(b.1K!=m[3])6 E().o(c);k{4[0]=b;4.j=1;6 4}k c=[]}}k 6 X E(a).o(c)}k 7(E.1b(c))6 X E(A)[E.Q.1j?\"1j\":\"1P\"](c);6 4.1k(c.n==p&&c||(c.U||c.j&&c!=11&&!c.I&&c[0]!=l&&c[0].I)&&E.1c(c)||[c])},U:\"1.2.1\",24:5(){6 4.j},j:0,R:5(a){6 a==l?E.1c(4):4[a]},v:5(a){9 b=E(a);b.1g=4;6 b},1k:5(a){4.j=0;p.1h.1i.15(4,a);6 4},h:5(a,b){6 E.h(4,a,b)},1L:5(a){9 b=-1;4.h(5(i){7(4==a)b=i});6 b},z:5(f,d,e){9 c=f;7(f.n==M)7(d==l)6 4.j&&E[e||\"z\"](4[0],f)||l;k{c={};c[f]=d}6 4.h(5(a){C(9 b S c)E.z(e?4.27:4,b,E.1Z(4,c[b],e,a,b))})},1z:5(b,a){6 4.z(b,a,\"1A\")},10:5(e){7(K e!=\"1W\"&&e!=Y)6 4.1B().N(A.1y(e));9 t=\"\";E.h(e||4,5(){E.h(4.1u,5(){7(4.I!=8)t+=4.I!=1?4.1U:E.Q.10([4])})});6 t},12:5(b){7(4[0])E(b,4[0].1X).16().G(4[0]).V(5(){9 a=4;2a(a.P)a=a.P;6 a}).N(4);6 4},2c:5(a){6 4.h(5(){E(4).1x().12(a)})},2b:5(a){6 4.h(5(){E(4).12(a)})},N:5(){6 4.B(y,x,1,5(a){4.1o(a)})},1Y:5(){6 4.B(y,x,-1,5(a){4.G(a,4.P)})},1q:5(){6 4.B(y,O,1,5(a){4.1f.G(a,4)})},1n:5(){6 4.B(y,O,-1,5(a){4.1f.G(a,4.1T)})},1C:5(){6 4.1g||E([])},o:5(t){9 b=E.V(4,5(a){6 E.o(t,a)});6 4.v(/[^+>] [^+>]/.1l(t)||t.1M(\"..\")>-1?E.28(b):b)},16:5(e){9 f=4.V(5(){6 4.1e?E(4.1e)[0]:4.1w(x)});9 d=f.o(\"*\").14().h(5(){7(4[F]!=l)4[F]=Y});7(e===x)4.o(\"*\").14().h(5(i){9 c=E.17(4,\"1E\");C(9 a S c)C(9 b S c[a])E.1D.13(d[i],a,c[a][b],c[a][b].17)});6 f},1G:5(t){6 4.v(E.1b(t)&&E.18(4,5(b,a){6 t.15(b,[a])})||E.W(t,4))},1V:5(t){6 4.v(t.n==M&&E.W(t,4,x)||E.18(4,5(a){6(t.n==p||t.U)?E.T(a,t)<0:a!=t}))},13:5(t){6 4.v(E.1Q(4.R(),t.n==M?E(t).R():t.j!=l&&(!t.H||E.H(t,\"1H\"))?t:[t]))},1a:5(a){6 a?E.W(a,4).j>0:O},1J:5(a){6 4.1a(\".\"+a)},29:5(b){7(b==l){7(4.j){9 c=4[0];7(E.H(c,\"Z\")){9 e=c.23,a=[],J=c.J,q=c.1m==\"Z-q\";7(e<0)6 Y;C(9 i=q?e:0,1d=q?e+1:J.j;i<1d;i++){9 d=J[i];7(d.22){9 b=E.1r.1R&&!d.1p[\"L\"].25?d.10:d.L;7(q)6 b;a.1i(b)}}6 a}k 6 4[0].L.21(/\\r/g,\"\")}}k 6 4.h(5(){7(b.n==p&&/20|1s/.1l(4.1m))4.1t=(E.T(4.L,b)>=0||E.T(4.1S,b)>=0);k 7(E.H(4,\"Z\")){9 a=b.n==p?b:[b];", a: 62, c: 137, k: "||||this|function|return|if||var||||||||each||length|else|undefined||constructor|find|Array|one|||||pushStack||true|arguments|attr|document|domManip|for||||insertBefore|nodeName|nodeType|options|typeof|value|String|append|false|firstChild|fn|get|in|inArray|jquery|map|multiFilter|new|null|select|text|window|wrapAll|add|andSelf|apply|clone|data|grep|init|is|isFunction|makeArray|max|outerHTML|parentNode|prevObject|prototype|push|ready|setArray|test|type|after|appendChild|attributes|before|browser|checkbox|checked|childNodes|clean|cloneNode|contents|createTextNode|css|curCSS|empty|end|event|events|exec|filter|form|getElementById|hasClass|id|index|indexOf|instanceof|jQuery|load|merge|msie|name|nextSibling|nodeValue|not|object|ownerDocument|prepend|prop|radio|replace|selected|selectedIndex|size|specified|string|style|unique|val|while|wrap|wrapInner" },
  { name: "Dojo", p: "6(C 2==\"s\"){(4(){6(C 3[\"h\"]==\"s\"){3.h={}}6((!3[\"c\"])||(!c[\"2s\"])){3.c={}}5 1D=[\"2c\",\"2j\",\"o\",\"2m\",\"2n\",\"1E\",\"2u\",\"2v\",\"2w\",\"2D\",\"2H\",\"2I\",\"2Q\",\"2R\",\"2U\",\"2Y\"];5 i=0,Q;1e(Q=1D[i++]){6(!c[Q]){c[Q]=4(){}}}6(C 3[\"2\"]==\"s\"){3.2={}}2.P=3;5 12={2z:a,2b:a,2e:\"\",2d:\"\",2B:\"\",2G:j,2k:a};O(5 H z 12){6(C h[H]==\"s\"){h[H]=12[H]}}5 1s=[\"1T\",\"1Z\",\"20\",\"1W\"];5 t;1e(t=1s.2M()){2[\"2x\"+t]=a}})();2.1H=h.1H;2.1d={1I:0,1K:9,1L:0,1F:\"\",1N:1X(\"$1Y: 1R $\".1J(/[0-9]+/)[0]),2T:4(){1Q(2.1d){7 1I+\".\"+1K+\".\"+1L+1F+\" (\"+1N+\")\"}}};2.13=4(1t,1u,1v){5 k=1v||2.P;O(5 i=0,p;k&&(p=1t[i]);i++){k=(p z k?k[p]:(1u?k[p]={}:s))}7 k};2.2L=4(1w,1x,1g){5 R=1w.1b(\".\"),p=R.1M(),b=2.13(R,j,1g);7(b&&p?(b[p]=1x):s)};2.1G=4(1h,1i,1j){7 2.13(1h.1b(\".\"),1i,1j)};2.2o=4(1k,b){7!!2.1G(1k,a,b)};2[\"y\"]=4(S){7 2.P.y?2.P.y(S):y(S)};2.2l=4(1l,T,U){5 E=\"1U: \"+1l;6(T){E+=\" \"+T}6(U){E+=\" -- 2Z 2g 2J z 1d: \"+U}c.o(E)};2.2p=4(1m,V){5 X=\"1V: \"+1m+\" -- 1S 2P 2S 2h 30 2E.\";6(V){X+=\" \"+V}c.o(X)};(4(){5 Y={1z:{},J:0,26:{},15:{2:{19:\"2\",D:\".\"},16:{19:\"16\",D:\"../2X/16\"},1c:{19:\"1c\",D:\"1c\"}},1A:4(Z){5 A=3.15;7 1f(A[Z]&&A[Z].D)},23:4(F){5 A=3.15;6(3.1A(F)){7 A[F].D}7 F},L:[],v:a,m:[],M:[],K:a};O(5 10 z Y){2[10]=Y[10]}})();2.27=4(G,11,f){5 8=(((G.2i(0)==\"/\"||G.1J(/^\\w+:/)))?\"\":3.2f)+G;6(h.1B&&2.2y){8+=\"?\"+21(h.1B).2K(/\\W+/g,\"\")}1P{7!11?3.14(8,f):3.1y(8,11,f)}1C(e){c.o(e);7 a}};2.14=4(8,f){6(3.L[8]){7 j}5 u=3.25(8,j);6(!u){7 a}3.L[8]=j;3.L.B(8);6(f){u=\"(\"+u+\")\"}5 1n=2[\"y\"](u+\"\\r\\n//@ 2N=\"+8);6(f){f(1n)}7 j};2.1y=4(8,1o,f){5 1a=a;1P{1a=3.14(8,f)}1C(e){c.o(\"2q 2C \",8,\" 1Q 1E: \",e)}7 1f(1a&&3.1z[1o])};2.18=4(){3.K=j;3.v=j;5 q=3.m;3.m=[];O(5 x=0;x<q.l;x++){q[x]()}3.K=a;6(2.v&&2.J==0&&3.m.l>0){2.I()}};2.2V=4(){5 q=3.M;1e(q.l){(q.1M())()}};2.29=4(b,1p){5 d=2;6(N.l==1){d.m.B(b)}17{6(N.l>1){d.m.B(4(){b[1p]()})}}6(d.v&&d.J==0&&!d.K){d.I()}};2.2a=4(b,1q){5 d=2;6(N.l==1){d.M.B(b)}17{6(N.l>1){d.M.B(4(){b[1q]()})}}};2.28=4(){6(3.v){7}6(3.J>0){c.o(\"2r 2O z 2t!\");7}2.I()};2.I=4(){6(C 1O==\"2F\"||(h[\"2W\"]&&2.2A)){1O(\"2.18();\",0)}17{2.18()}};2.24=4(1r){5 22=1r.1b(\".\");", a: 62, c: 187, k: "||dojo|this|function|var|if|return|uri||false|obj|console|||cb||djConfig||true|_b|length|_loaders||debug||mll||undefined||_2d|_postLoad|||eval|in|mp|push|typeof|value|_1d|_24|_27|_5|_callLoaded|_inFlightCount|_loadNotifying|_loadedUrls|_unloaders|arguments|for|global|tn|_11|_19|_1b|_1c|_1f||_20|_21|_22|_26|_28|_4|_getProp|_loadUri|_modulePrefixes|doh|else|loaded|name|ok|split|tests|version|while|Boolean|_10|_14|_15|_16|_17|_1a|_1e|_2e|_30|_37|_3a|_3c|_6|_8|_9|_a|_e|_f|_loadUriAndCheck|_loadedModules|_moduleHasPrefix|cacheBust|catch|cn|error|flag|getObject|locale|major|match|minor|patch|pop|revision|setTimeout|try|with|10315|APIs|Browser|DEPRECATED|EXPERIMENTAL|Mobile|Number|Rev|Rhino|Spidermonkey|String|_3d|_getModulePrefix|_getModuleSymbols|_getText|_hasResource|_loadPath|_modulesLoaded|addOnLoad|addOnUnload|allowQueryConfig|assert|baseRelativePath|baseScriptUri|baseUrl|be|change|charAt|count|delayMozLoadingFix|deprecated|dir|dirxml|exists|experimental|failed|files|firebug|flight|group|groupEnd|info|is|isBrowser|isDebug|isOpera|libraryScriptUri|loading|log|notice|object|preventBackButtonFix|profile|profileEnd|removed|replace|setObject|shift|sourceURL|still|subject|time|timeEnd|to|toString|trace|unloaded|useXDomain|util|warn|will|without" },
  { name: "Prototype", p: "6 u={1G:'1.5.1z',v:'(?:<F.*?>)((\\n|\\r|.)*?)(?:<\\/F>)',1R:3(){},K:3(x){4 x}};6 11={1b:3(){4 3(){2.1h.15(2,h)}}};6 1C=E o();o.Q=3(M,a){S(6 W 1Y a){M[W]=a[W]}4 M};o.C=3(b){10{d(b==H)4'H';d(b==1o)4'1o';4 b.C?b.C():b.Z()}18(e){d(e 21 1E)4'...';2b e}};12.k.17=3(){6 w=2,J=$A(h),b=J.25();4 3(){4 w.15(b,J.1N($A(h)))}};12.k.1I=3(b){6 w=2;4 3(P){4 w.1K(b,P||2k.P)}};o.Q(1D.k,{2e:3(){6 N=2.Z(16);d(2<16)4'0'+N;4 N},29:3(){4 2+1},2c:3(D){$R(0,2,1y).1P(D);4 2}});6 1F={2a:3(){6 X;S(6 i=0;i<h.8;i++){6 1j=h[i];10{X=1j();1J}18(e){}}4 X}};6 13=11.1b();13.k={1h:3(y,B){2.y=y;2.B=B;2.z=1e;2.1s()},1s:3(){24(2.1p.17(2),2.B*1A)},1p:3(){d(!2.z){10{2.z=1y;2.y()}1V{2.z=1e}}}};o.Q(14.k,{q:3(j,9){6 t='',a=2,7;9=h.1L.V(9);2j(a.8>0){d(7=a.7(j)){t+=a.Y(0,7.1g);t+=(9(7)||'').Z();a=a.Y(7.1g+7[0].8)}1Q{t+=a,a=''}}4 t},28:3(j,9,p){9=2.q.V(9);p=p===H?1:p;4 2.q(j,3(7){d(--p<0)4 7[0];4 9(7)})},23:3(j,D){2.q(j,D);4 2},2g:3(8,m){8=8||1B;m=m===H?'...':m;4 2.8>8?2.Y(0,8-m.8)+m:2},26:3(){4 2.l(/^\\s+/,'').l(/\\s+$/,'')},1u:3(){4 2.l(/<\\/?[^>]+>/1W,'')},27:3(){4 2.l(E I(u.v,'1f'),'')},1d:3(){6 1m=E I(u.v,'1f');6 1n=E I(u.v,'1X');4(2.7(1m)||[]).1l(3(1t){4(1t.7(1n)||['',''])[1]})},1U:3(){4 2.1d().1l(3(F){4 1T(F)})},1S:3(){6 c=O.1c('c');6 1w=O.1O(2);c.1H(1w);4 c.1i},2i:3(){6 c=O.1c('c');c.1i=2.1u();4 c.1a[0]?c.1a[0].22:''},2f:3(){6 1r=2.7(/^\\??(.*)$/)[1].G('&');4 1r.20({},3(U,1q){6 T=1q.G('=');U[T[0]]=T[1];4 U})},2d:3(){4 2.G('')},1M:3(){6 f=2.G('-');d(f.8==1)4 f[0];6 L=2.1Z('-')==0?f[0].19(0).1x()+f[0].1v(1):f[0];S(6 i=1,1k=f.8;i<1k;i++){6 s=f[i];L+=s.19(0).1x()+s.1v(1)}4 L},C:3(){4\"'\"+2.l(/\\\\/g,'\\\\\\\\').l(/'/g,'\\\\\\'')+\"'\"}});14.k.q.V=3(9){d(2h 9=='3')4 9;", a: 62, c: 145, k: "||this|function|return||var|match|length|replacement|source|object|div|if||oStringList||arguments||pattern|prototype|replace|truncation||Object|count|gsub|||result|Prototype|ScriptFragment|__method||callback|currentlyExecuting||frequency|inspect|iterator|new|script|split|undefined|RegExp|args||camelizedString|destination|digits|document|event|extend||for|pair|params|prepareReplacement|property|returnValue|slice|toString|try|Class|Function|PeriodicalExecuter|String|apply||bind|catch|charAt|childNodes|create|createElement|extractScripts|false|img|index|initialize|innerHTML|lambda|len|map|matchAll|matchOne|null|onTimerEvent|pairString|pairs|registerCallback|scriptTag|stripTags|substring|text|toUpperCase|true|0_RC_0|1000|30|Abstract|Number|RangeError|Try|Version|appendChild|bindAsEventListener|break|call|callee|camelize|concat|createTextNode|each|else|emptyFunction|escapeHTML|eval|evalScripts|finally|gi|im|in|indexOf|inject|instanceof|nodeValue|scan|setInterval|shift|strip|stripScripts|sub|succ|these|throw|times|toArray|toColorPart|toQueryParams|truncate|typeof|unescapeHTML|while|window" },
);

const digitByte = (d: Int): Byte =>
  (d < 10 ? d + 48 : d < 36 ? d + 87 : d + 29).toByteWrapping();

const encodeBaseLoop = (n: Int, base: NonZero, acc: string): string => {
  const d = byteOf(digitByte(n % base)).text().orElse("");
  const next = `${d}${acc}`;
  return n < base ? next : encodeBaseLoop(n / base, base, next);
};

const encodeBase = (n: Int, base: NonZero): string => encodeBaseLoop(n, base, "");

const buildDictStep = (
  words: List<string>,
  idx: Int,
  base: NonZero,
  d: Dict<string, Bytes>,
): Dict<string, Bytes> => {
  const code = encodeBase(idx, base);
  const w = words.get(idx).orElse("");
  const val = utf8(w.length() > 0 ? w : code);
  return buildDictLoop(words, idx - 1, base, d.set(code, val));
};

const buildDictLoop = (
  words: List<string>,
  idx: Int,
  base: NonZero,
  d: Dict<string, Bytes>,
): Dict<string, Bytes> =>
  idx < 0 ? d : buildDictStep(words, idx, base, d);

const isWordChar = (c: Int): boolean =>
  (c >= 48 && c <= 57) || (c >= 65 && c <= 90) || (c >= 97 && c <= 122) || c === 95;

const scanWordEnd = (data: Bytes, i: Int): Int =>
  i < data.length() && isWordChar(data.at(i).orElse(0)) ? scanWordEnd(data, i + 1) : i;

const scanNonWordEnd = (data: Bytes, i: Int): Int =>
  i < data.length() && !isWordChar(data.at(i).orElse(0)) ? scanNonWordEnd(data, i + 1) : i;

const replaceWordAt = (data: Bytes, i: Int, d: Dict<string, Bytes>, parts: List<Bytes>): Bytes => {
  const wEnd = scanWordEnd(data, i + 1);
  const tokBytes = data.slice(i, wEnd);
  const tok = tokBytes.text().orElse("");
  return replaceWords(data, wEnd, d, parts.append(d.get(tok).orElse(tokBytes)));
};

const replaceNonWordAt = (data: Bytes, i: Int, d: Dict<string, Bytes>, parts: List<Bytes>): Bytes => {
  const nwEnd = scanNonWordEnd(data, i + 1);
  return replaceWords(data, nwEnd, d, parts.append(data.slice(i, nwEnd)));
};

const replaceWords = (data: Bytes, i: Int, d: Dict<string, Bytes>, parts: List<Bytes>): Bytes =>
  i >= data.length() ? joinBytes(parts)
  : isWordChar(data.at(i).orElse(0)) ? replaceWordAt(data, i, d, parts)
  : replaceNonWordAt(data, i, d, parts);

const unpack = (pl: PackedPayload): Bytes => {
  const base = pl.a.nonZero().orElse(62);
  const words = pl.k.split("|");
  const d = buildDictLoop(words, pl.c - 1, base, dict<string, Bytes>());
  return replaceWords(utf8(pl.p), 0, d, list<Bytes>());
};

const hashBytes = (b: Bytes, i: Int, h: Int): Int =>
  i >= b.length() ? h : hashBytes(b, i + 1, (h * 31 + b.at(i).orElse(0)).and(2147483647));

type IterRes = { readonly totalLen: Int; readonly hash: Int; readonly summary: string };

const runOnePassStep = (idx: Int, totalLen: Int, h: Int, parts: List<string>): IterRes => {
  const pl = payloads.at(idx);
  const unpacked = unpack(pl);
  const nextH = hashBytes(unpacked, 0, h);
  const info = `${pl.name}=${unpacked.length().show()}`;
  return runOnePass(idx + 1, totalLen + unpacked.length(), nextH, parts.append(info));
};

const runOnePass = (idx: Int, totalLen: Int, h: Int, parts: List<string>): IterRes =>
  idx >= payloads.len()
    ? { totalLen: totalLen, hash: h, summary: join(parts, " ") }
    : runOnePassStep(idx, totalLen, h, parts);

const roundsStep = (n: Int, grandTotal: Int, h: Int): string => {
  const r = runOnePass(0, 0, h, list<string>());
  return rounds(n - 1, grandTotal + r.totalLen, r.hash, r.summary);
};

const rounds = (n: Int, grandTotal: Int, h: Int, lastSummary: string): string =>
  n <= 0
    ? `total=${grandTotal.show()} hash=${h.show()} ${lastSummary}`
    : roundsStep(n, grandTotal, h);

export const main: Main = rounds(90, 0, 17, "");
