import { Cor, Def, Eq, Lem, M, Pf, Prop, Rule, Sec, Thm } from "@/components/tex";

/**
 * Twin dipole: two halves of a single pair.
 * Xolotl and Quetzalcoatl arrive together and remain apart.
 */
export function TwinDipole() {
  return (
    <>
      <Sec n="T" title="Twin dipole: two halves of a single pair">
        <p>
          Xolotl and Quetzalcoatl are twins that remain apart once born, and
          that always arrive together. One, then the other. Two halves of a
          single twin pair. Separate, and so also together: parts apart become
          whole together by two, as twins, once.
        </p>
        <p>
          That is the geometric object constructed here. A twin pair is a
          dipole. The dipole is the object. Two points in a list is a later
          reading. Presentation is the von Neumann bridge of the letters:
        </p>
        <Eq>{"U\\bigl((p,p+2)\\bigr)=\\bigl((p,p+2),\\,\\Delta(p,p+2)\\bigr)"}</Eq>
        <p>
          The pair presents together with its corridor certificate. The
          certificate vanishes exactly on gap two:
        </p>
        <Eq>
          {
            "\\Delta(p,q)=\\sin\\Bigl(\\frac{\\pi\\lvert p-q\\rvert}{2}\\Bigr),\\qquad \\Delta(p,p+2)=\\sin\\pi=0"
          }
        </Eq>
        <p>
          Vanishing marks the corridor. Two denominations occupy that corridor.
          They occupy it as one event: one, then the other, on the odd axis.
          They remain distinct once born. After the unique overlap at five,
          they never occupy a shared vertex again.
        </p>

        <Def n="T.1" title="Dipole">
          <p>
            A twin dipole is an ordered pair of odd primes{" "}
            <M>{"(p,\\,p+2)"}</M>. The lower term is the first appearance; the
            upper term is the second. The interval they span has length two.
            The midpoint of that interval is the integer <M>{"p+1"}</M>, which
            is even, hence composite past two, and so remains off the odd axis.
            The two primes therefore remain apart: the midpoint they share is
            spent by the parity singularity.
          </p>
        </Def>

        <Lem n="T.2" title="Parity singularity, as written in the letters">
          <p>
            Two is the parity singularity: the even prime, and the point where
            integer motion splits into even and odd phase. Every prime past two
            occupies the odd axis{" "}
            <M>{"\\mathcal O=\\{1+2k:k\\ge 0\\}"}</M>. Every gap between such
            primes is an even integer <M>{"2n"}</M> with <M>{"n\\ge 1"}</M>.
            The case <M>{"n=1"}</M> is the twin dipole.
          </p>
        </Lem>
        <Pf>
          <p>
            An odd integer plus an odd integer is even. The difference of two
            odd primes is even. Writing that even difference as{" "}
            <M>{"2n"}</M> is the definition of <M>n</M>. The dipole is the case
            of unit <M>n</M>.
          </p>
        </Pf>

        <Lem n="T.3" title="First odd-prime modulus, as written">
          <p>
            Three is the first odd-prime modulus that makes the split
            determinant. For every prime <M>p</M> greater than three, primality
            occupies the residue classes
          </p>
          <Eq>{"p\\equiv\\pm 1\\pmod{6}"}</Eq>
        </Lem>
        <Pf>
          <p>
            Residues modulo six: classes <M>{"0,2,4"}</M> are even, composite
            past two; class <M>3</M> is divisible by three, composite past
            three; remaining classes <M>1</M> and <M>{"5\\equiv -1\\pmod 6"}</M>
            . Those two classes are the rails.
          </p>
        </Pf>

        <Thm n="T.4" title="Dipole form past the initial singularity">
          <p>
            A twin dipole past the initial singularity has the form
          </p>
          <Eq>{"(6m-1,\\,6m+1)"}</Eq>
          <p>
            Its exterior neighbors carry the mod-three torsion:
          </p>
          <Eq>
            {
              "(6m-1)-2=3(2m-1),\\qquad (6m+1)+2=3(2m+1)"
            }
          </Eq>
        </Thm>
        <Pf>
          <p>
            Two residues <M>{"\\pm 1\\pmod 6"}</M> at distance two are
            neighbours of a multiple of six. Writing that multiple as{" "}
            <M>{"6m"}</M> gives the displayed pair. Subtracting two from the
            lower term produces <M>{"6m-3=3(2m-1)"}</M>. Adding two to the
            upper term produces <M>{"6m+3=3(2m+1)"}</M>. Both exteriors lie on
            the three-rail.
          </p>
        </Pf>

        <Thm n="T.5" title="Unique shared vertex">
          <p>
            Five is the unique prime that occupies two twin dipoles. Those
            dipoles are
          </p>
          <Eq>{"(3,5)\\qquad\\text{and}\\qquad(5,7)"}</Eq>
          <p>
            This is the unique place the twins touch at birth. Thereafter they
            remain apart.
          </p>
        </Thm>
        <Pf>
          <p>
            A prime occupying two dipoles is the centre of a symmetric triple
            of gap two: <M>{"p-2,\\,p,\\,p+2"}</M> all prime. The three terms
            occupy three consecutive odd integers, hence all three classes
            modulo three. Exactly one term is divisible by three. Primality of
            that term forces it to equal three. Placement of three as centre
            would require <M>{"1"}</M> and <M>5</M> as neighbours, and one is
            composite as a unit rather than as a prime past one. Placement of
            three as upper term would require a positive lower term two less
            than one. Placement of three as lower term gives{" "}
            <M>{"3,5,7"}</M>. Hence the unique double occupancy is five, as
            shared member of <M>{"(3,5)"}</M> and <M>{"(5,7)"}</M>.
          </p>
        </Pf>

        <p>
          Xolotl and Quetzalcoatl: two appearances of one Venus, morning and
          evening, never simultaneous as two suns, always sequential halves of
          one cycle. The unique touch at birth is the shared vertex five, which
          is also the shared centre of those two dipoles, and the modular level{" "}
          <M>{"X_0(5)"}</M> of the letters. After that vertex, each dipole is a
          pair of distinct residue classes. They arrive together: corridor
          vanishing is one event. They remain apart: the midpoint is even, the
          exteriors lie on the three-rail, and Theorem T.5 forbids a later
          shared vertex.
        </p>

        <Thm n="T.6" title="Four classes modulo twelve, two of them live">
          <p>
            Every twin dipole of primes larger than three occupies the classes{" "}
            <M>{"5"}</M> or <M>{"11\\pmod{12}"}</M> at the lower term. The four
            units modulo twelve are the Galois group of the Pythagorean
            cyclotomic field <M>{"\\mathbb Q(\\zeta_{12})"}</M>. Two of those
            four units carry live dipoles; the other two send the upper term
            onto a multiple of three.
          </p>
        </Thm>
        <Pf>
          <p>
            Primes larger than three occupy <M>{"1,5,7,11\\pmod{12}"}</M>. For
            a pair <M>{"(p,p+2)"}</M>:
          </p>
          <Eq>
            {
              "p\\equiv 1\\pmod{12}\\ \\Longrightarrow\\ p+2\\equiv 3\\pmod{12}"
            }
          </Eq>
          <Eq>
            {
              "p\\equiv 7\\pmod{12}\\ \\Longrightarrow\\ p+2\\equiv 9\\pmod{12}"
            }
          </Eq>
          <Eq>
            {
              "p\\equiv 5\\pmod{12}\\ \\Longrightarrow\\ p+2\\equiv 7\\pmod{12}"
            }
          </Eq>
          <Eq>
            {
              "p\\equiv 11\\pmod{12}\\ \\Longrightarrow\\ p+2\\equiv 1\\pmod{12}"
            }
          </Eq>
          <p>
            Classes three and nine modulo twelve are divisible by three, hence
            composite past three. Classes five with seven, and eleven with one,
            are coprime to two and to three. Those are the live rails. They are
            exactly two of the four units of{" "}
            <M>{"(\\mathbb Z/12\\mathbb Z)^\\times"}</M>.
          </p>
        </Pf>

        <Thm n="T.7" title="Symmetric triples, as written">
          <p>
            For the form <M>{"[p-2n,\\,p,\\,p+2n]"}</M>: when three leaves a
            remainder on <M>n</M>, every prime symmetric triple is{" "}
            <M>{"3,\\,3+2n,\\,3+4n"}</M> with the two further terms prime. In
            particular <M>{"n=1"}</M> gives the unique triple{" "}
            <M>{"3,5,7"}</M> and <M>{"n=2"}</M> gives the unique triple{" "}
            <M>{"3,7,11"}</M>.
          </p>
        </Thm>
        <Pf>
          <p>
            When <M>n</M> occupies <M>1</M> or <M>2</M> modulo three, the
            difference <M>{"2n"}</M> generates <M>{"\\mathbb Z/3\\mathbb Z"}</M>
            , so the three terms occupy all three classes modulo three, and
            exactly one term is divisible by three. Primality forces that
            multiple to be three. For <M>{"n\\ge 1"}</M> the only placement of
            three in a positive symmetric triple is as the lower term. For{" "}
            <M>{"n=1"}</M> the further terms are <M>{"5,7"}</M>. For{" "}
            <M>{"n=2"}</M> they are <M>{"7,11"}</M>.
          </p>
        </Pf>

        <p>
          These deductions construct even gaps <M>{"2n"}</M> as equal distances
          among irreducible degrees of the swept interval. Indefinite
          continuation of prime pairs at each even distance <M>{"2n"}</M> is
          the statement that carries Polignac’s name, attached after this
          geometry. The dipole at <M>{"n=1"}</M> is the twin object: two
          halves, one corridor, unique shared vertex at five, thereafter apart,
          always arriving together.
        </p>

        <Prop n="T.8" title="Octatonic transport, as written">
          <p>
            Whole equals two. Half equals one. Cyclic prepositional transport
            is diagonal motion on that scalar. The dipole gap is one whole step
            of the octatonic walk: two odd units, one even midpoint spent by
            parity.
          </p>
        </Prop>

        <Lem n="T.9" title="Geometric series of an irreducible covering">
          <p>
            For a prime <M>p</M> and <M>{"\\operatorname{Re}s>0"}</M>,
          </p>
          <Eq>
            {
              "\\sum_{k=0}^{\\infty}p^{-ks}=\\frac{1}{1-p^{-s}}"
            }
          </Eq>
          <p>
            The ratio is <M>{"p^{-s}"}</M>. Its modulus is{" "}
            <M>{"p^{-\\sigma}"}</M>, strictly less than one. Convergence of
            each such series is the geometry of repeated covering by{" "}
            <M>{"E_p"}</M>: each further winding multiplies the weight by the
            same ratio. The Euler product of covering degrees is the product of
            these series over irreducibles, and that product converges for{" "}
            <M>{"\\operatorname{Re}s>1"}</M>.
          </p>
        </Lem>
        <Pf>
          <p>
            Finite partial sums:{" "}
            <M>
              {
                "\\sum_{k=0}^{N}r^{k}=(1-r^{N+1})/(1-r)"
              }
            </M>
            for <M>{"r=p^{-s}\\neq 1"}</M>. Sending <M>N</M> to infinity,{" "}
            <M>{"r^{N+1}\\to 0"}</M> because <M>{"\\lvert r\\rvert<1"}</M>. The
            identity follows. The Euler product is unique factorization of
            degrees, already written.
          </p>
        </Pf>

        <Thm n="T.10" title="Brun convergence of the dipole reciprocal">
          <p>
            Brun, 1919: the series of reciprocals of lower terms of twin
            dipoles converges,
          </p>
          <Eq>
            {
              "\\sum_{\\substack{p\\\\(p,p+2)\\text{ dipole}}}\\frac1p<\\infty"
            }
          </Eq>
          <p>
            This is a named classical theorem, used as stated. Its place here
            is geometric. A dipole occupies the vanishing corridor
          </p>
          <Eq>{"\\Delta(p,p+2)=\\sin\\pi=0"}</Eq>
          <p>
            that node is a single point of the odd axis, the spent midpoint{" "}
            <M>{"p+1"}</M> even. Reciprocation <M>{"x\\mapsto 1/x"}</M> folds
            the ray onto the compact chroma <M>{"[0,1)"}</M>. Full irreducible
            address <M>{"\\sum 1/p"}</M> diverges (Euler: the Euler product at
            the pole <M>{"s=1"}</M> of <M>Z</M>). Dipole address occupies a
            node of that axis, a vanishing of sine, a corridor of gap two.
            Occupancy of a node is thinner than occupancy of the axis. Brun
            records that thinness as convergence of the reciprocal series.
            Convergence is the geometry of a node under reciprocation: the
            harmonic series of a point, against the harmonic series of a line.
          </p>
        </Thm>
        <Pf>
          <p>
            The vanishing <M>{"\\sin\\pi=0"}</M> is the corridor certificate
            already written. The midpoint of every dipole is even, hence spent
            by the parity singularity: one degree of freedom is already spent
            before primality of the two endpoints is asked. Euler’s series{" "}
            <M>{"\\sum_p 1/p"}</M> is the logarithmic derivative of the Euler
            product at the edge of convergence of <M>Z</M>. Restricting the
            sum to those primes whose partner at distance two is likewise
            irreducible is restriction to the node. Brun’s theorem is the
            evaluation of that restricted reciprocal series: it converges.
            Geometric series (Lemma T.9) is the local model of convergence
            along a covering; Brun is the global model of convergence along a
            node of two coverings locked at gap two.
          </p>
        </Pf>
      </Sec>
    </>
  );
}
