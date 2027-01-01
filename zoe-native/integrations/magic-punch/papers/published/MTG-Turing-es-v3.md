# Magic: The Gathering es completo en el sentido de Turing

**Alex Churchill**  
Investigador independiente, Reino Unido  
http://www.myhomepage.edu  
alex.churchill@cantab.net

**Stella Biderman**  
LucyLabys, Georgia Institute of Technology, Atlanta, GA, EE. UU.  
Booz Allen Hamilton, Atlanta, EE. UU.  
http://www.stellabiderman.com  
stellabiderman@gatech.edu

**Austin Herrick**  
Penn Wharton Budget Model, University of Pennsylvania, Filadelfia, PA, EE. UU.  
aherrick@wharton.upenn.edu

_Traducción no oficial al español de la edición publicada de Churchill, Biderman y Herrick, «Magic: The Gathering Is Turing Complete», FUN 2021, LIPIcs 157, artículo 9, pp. 9:1–9:19, publicada el 16 de septiembre de 2020. DOI: https://doi.org/10.4230/LIPIcs.FUN.2021.9. © Alex Churchill, Stella Biderman y Austin Herrick. Licencia Creative Commons Attribution 3.0 Unported (https://creativecommons.org/licenses/by/3.0/). Las modificaciones introducidas se limitan a la traducción y su composición editorial; se conservan las identidades originales de las cartas._

## Resumen

Magic: The Gathering es un popular juego de cartas coleccionables sobre combates mágicos, famoso por su complejidad. En este artículo demostramos que jugar de manera óptima a Magic en el mundo real es al menos tan difícil como el problema de la parada. Esto da una respuesta afirmativa a la pregunta «¿existe algún juego del mundo real en el que el juego perfecto sea indecidible según las reglas con las que se juega habitualmente?», cuestión que lleva abierta una década [1, 9]. Para ello presentamos una metodología que permite insertar una máquina de Turing arbitraria en una partida de Magic de modo que el primer jugador tenga garantizada la victoria si y solo si la máquina de Turing se detiene. Nuestro resultado se aplica al modo en que se juega realmente a Magic, puede alcanzarse mediante mazos de tamaño estándar válidos para torneos y no depende del azar ni de información oculta. Nuestro resultado es, asimismo, muy inusual, pues en la construcción todas las jugadas de ambos jugadores son forzosas. Esto demuestra que incluso determinar quién ganará una partida en la que ninguno de los jugadores tenga que tomar una decisión no trivial durante el resto de la partida es indecidible. Concluimos con una discusión de las implicaciones para una teoría computacional unificada de los juegos y unas observaciones acerca de la posibilidad de jugar con tal disposición en un torneo.

**Clasificación temática ACM 2012:** Teoría de la computación → Teoría algorítmica de juegos.

**Palabras y frases clave:** Máquinas de Turing, teoría de la computabilidad, Magic: The Gathering, juegos de dos jugadores.

**Identificador de objeto digital:** 10.4230/LIPIcs.FUN.2021.9.

**Versión relacionada:** una prepublicación de este artículo está disponible en https://arxiv.org/abs/1904.09828.

**Agradecimientos:** Agradecemos a C-Y. Howe su ayuda para simplificar considerablemente nuestra construcción de la máquina de Turing, y a Adam Yedidia y Edwin Thomson sus conversaciones acerca del diseño y la construcción de máquinas de Turing.

10th International Conference on Fun with Algorithms (FUN 2021). Editores: Martin Farach-Colton, Giuseppe Prencipe y Ryuhei Uehara; artículo n.º 9; pp. 9:1–9:19. Leibniz International Proceedings in Informatics. Schloss Dagstuhl – Leibniz-Zentrum für Informatik, Dagstuhl Publishing, Alemania.

## 1. Introducción

Magic: The Gathering (también conocido como Magic) es un popular juego de cartas coleccionables propiedad de Wizards of the Coast. Desde el punto de vista formal, es un juego estocástico de cartas, de dos jugadores, de suma cero y con información imperfecta, lo que lo sitúa en la misma categoría que juegos como el póquer y corazones. A diferencia de dichos juegos, los jugadores diseñan sus propios mazos personalizados a partir de un conjunto de más de 20.000 cartas distintas. La estrategia polifacética de Magic lo ha convertido en un tema popular en la investigación de inteligencia artificial.

En este artículo examinamos Magic: The Gathering desde el punto de vista de la teoría algorítmica de juegos, considerando la complejidad computacional de determinar quién ganará una partida. Como la mayoría de los juegos tienen límites finitos de complejidad (por ejemplo, el tamaño del tablero), la mayor parte de la investigación sobre teoría algorítmica de juegos del mundo real ha estudiado principalmente generalizaciones de juegos habituales, en lugar de sus versiones reales. Se ha descubierto que unos pocos juegos del mundo real tienen una complejidad no trivial, entre ellos puntos y cajas, Jenga y Tetris [7]. Creemos que, antes de este trabajo, no se conocía ningún juego del mundo real más difícil que NP.

Incluso al considerar juegos generalizados, se conocen muy pocos ejemplos de juegos indecidibles. En un plano abstracto, el Team Computation Game [8] demuestra que algunos juegos pueden ser indecidibles si son una clase particular de juego por equipos con información imperfecta. Los autores presentan también una construcción equivalente en su marco de lógica de restricciones (Constraint Logic), que Coulombe y Lynch (2018) [6] utilizaron para demostrar que algunos videojuegos, entre ellos Super Smash Bros Melee y Mario Kart, tienen generalizaciones indecidibles. La lógica de restricciones es un marco muy exitoso y flexible para modelar los juegos como computaciones.

El propósito de este artículo es presentar la primera demostración de que un juego, tal como se juega en el mundo real, puede ser indecidible. El núcleo del artículo es la construcción expuesta en la sección 4: una máquina universal de Turing insertada en una partida de Magic: The Gathering. Como podemos disponer que el vencedor de la partida quede determinado por el comportamiento de parada de la máquina de Turing, esta construcción establece el siguiente teorema:

**Teorema 1.** Determinar el resultado de una partida de Magic: The Gathering en la que todas las jugadas restantes son forzosas es indecidible.

### 1.1. Trabajos anteriores

Antes de este trabajo, no se conocía la existencia de juegos reales indecidibles. Demaine y Hearn (2009) [9] señalan que casi todos los juegos del mundo real son trivialmente decidibles, pues producen árboles de juego con caminos exclusivamente computables. Señalan además que Rengo Kriegspiel[^1] es «un juego al que juegan seres humanos que no es decidible de manera obvia; no conocemos ningún otro juego semejante». Auger y Teytaud (2012) [1] conjeturan que Rengo Kriegspiel es, de hecho, indecidible, y se plantea como problema abierto demostrar la indecidibilidad de algún juego real.

En general no se considera viable, para los juegos del mundo real, el método de insertar una máquina de Turing directamente en un juego [9]. Aunque algunos videojuegos de entorno abierto y de tipo sandbox, como Minecraft y Dwarf Fortress, admiten la construcción de máquinas de Turing, dichas máquinas carecen de relevancia estratégica y tales juegos se diseñaron deliberadamente para permitir simulaciones a gran escala. Por el contrario, la teoría formal predominante de los juegos de estrategia sostiene que la memoria ilimitada requerida para simular una máquina de Turing enteramente dentro de un juego infringiría la propia naturaleza del juego [8].

La complejidad computacional de Magic: The Gathering ha sido estudiada anteriormente por varios autores. Nuestro trabajo se inspira en [4], donde se demostró que Magic, con cuatro jugadores, puede simular una máquina de Turing bajo ciertos supuestos sobre el comportamiento de los jugadores. En aquel trabajo, Churchill conjetura que estas limitaciones pueden eliminarse y en [5] se analiza un trabajo preliminar en ese sentido. En [3] se investiga la complejidad computacional de verificar la legalidad de una decisión particular en Magic (bloquear) y se demuestra que es coNP-completa. También se han publicado diversos artículos sobre métodos algorítmicos y de inteligencia artificial para jugar a Magic, entre ellos Ward y Cowling (2009) [14], Cowling et al. (2012) [15] y Esche (2018) [10]. Esche (2018) considera brevemente la complejidad computacional teórica de Magic y enuncia un problema abierto cuya respuesta solo es afirmativa si los finales de partida de Magic son decidibles.

[^1]: Rengo Kriegspiel combina dos variantes de Go: Rengo, en la que dos jugadores forman un equipo y se alternan los turnos, y Shadow Go, en la que los jugadores solo pueden ver sus propias jugadas.

### 1.2. Nuestra contribución

Este artículo culmina el proyecto que Churchill (2012) [4] inició y Churchill et al. (2014) [5] continuaron: insertar una máquina universal de Turing en Magic: The Gathering de tal forma que determinar el resultado de la partida sea equivalente a determinar la parada de la máquina de Turing. Es el primer resultado que demuestra la existencia de un juego del mundo real para el cual determinar la estrategia ganadora no es computable, y responde afirmativamente a una cuestión abierta planteada por Demaine y Hearn [9] y Auger y Teytaud [1].

Nuestro resultado contribuye también a la bibliografía existente sobre la complejidad computacional de Magic: The Gathering [4, 3, 10]. Combinado con el teorema de Rice [12], responde asimismo negativamente a un problema abierto de Esche [10] al demostrar que la equivalencia entre dos estrategias para jugar a Magic es indecidible.

Este resultado plantea cuestiones fundamentales importantes acerca de la naturaleza misma de un juego. Como ya hemos explicado, la teoría formal predominante de los juegos sostiene que esta construcción es irrazonable, si no imposible, por lo que se hace necesaria una reconsideración de tales supuestos. En la sección 5.1 examinamos otros supuestos fundamentales de la lógica de restricciones que Magic: The Gathering infringe y presentamos nuestra interpretación de las implicaciones para una teoría unificada de los juegos.

### 1.3. Descripción general

El artículo está estructurado del siguiente modo. En la sección 2 ofrecemos los antecedentes de este trabajo, incluidos los trabajos anteriores sobre máquinas de Turing de Magic. En la sección 3 esbozamos la construcción y sus elementos fundamentales. En la sección 4 presentamos la construcción completa de una máquina universal de Turing insertada en una partida de Magic de dos jugadores. En la sección 5 analizamos las implicaciones de nuestro resultado para la teoría de juegos y para el mundo real.

El apéndice A ofrece una breve descripción de las reglas pertinentes de Magic para quienes no conocen el juego.

## 2. Preliminares

Una dificultad inicial de Magic: The Gathering es la codificación de la información. Algunas cartas piden a los jugadores que elijan un número. Aunque las Reglas Completas [16] no tratan las reglas sobre cómo especificar un número, la convención es que los jugadores pueden especificar los números de cualquier manera que ambos acepten. Por ejemplo, se permite elegir el número $2^{100}$ o $\lceil\log 177\rceil$. Esto plantea un problema que Fortanely [11] nos señaló. Considérese la siguiente situación: ambos jugadores controlan Lich, Transcendence y Laboratory Maniac. Entonces uno de ellos lanza Menacing Ogre. El efecto neto de esta jugada es el juego «quién puede nombrar el número más grande»: quien elija el número mayor gana en el acto. Si se permite a los jugadores emplear funciones suficientemente complicadas (pero bien definidas) para expresar sus elecciones, identificar el siguiente estado del tablero puede ser no computable incluso dadas las elecciones de los jugadores [2]. Para remediar esta situación, exigimos que los números especificados por un jugador se expresen en notación binaria estándar.[^2]

Creemos que con esta restricción Magic: The Gathering es computable en sus transiciones, lo que significa que la función que asigna al estado del tablero y a una jugada el estado siguiente del tablero es computable.[^3] Sin embargo, no está claro cómo demostrarlo, salvo mediante un análisis exhaustivo de las más de 20.000 cartas distintas del juego. Dejamos abierta esta cuestión para trabajos futuros:

**Conjetura 1.** La función que toma un estado del tablero y una jugada legal y devuelve el estado siguiente del tablero en Magic: The Gathering es computable.

En esta conjetura decimos «una jugada legal» porque tampoco es obvio que verificar si una jugada es legal sea computable. Chatterjee e Ibsen-Jensen [3] demuestran que verificar la legalidad de un tipo particular de acción en Magic: The Gathering es coNP-completo, pero por lo demás esta cuestión no ha sido considerada. De nuevo, la dejamos para trabajos futuros:

**Conjetura 2.** No existe un algoritmo para verificar la legalidad de una jugada en Magic: The Gathering.

[^2]: En Magic solo existen números enteros. Si un resultado no fuese entero, se redondea.

[^3]: Evitamos el término «juego computable», que se usa más habitualmente para indicar que el juego tiene una estrategia ganadora computable.

### 2.1. Máquinas de Turing de Magic anteriores

En Churchill (2012) [4], el autor presenta un final de partida de Magic: The Gathering en el que se inserta una máquina universal de Turing. No obstante, este trabajo presenta un problema importante desde el punto de vista de la teoría de la computabilidad: no es totalmente determinista. En varios puntos de la simulación, los jugadores pueden detener la computación en cualquier momento al optar por no utilizar efectos que dicen «puedes». Por ejemplo, Kazuul Warlord dice «Siempre que Kazuul Warlord u otro Ally entre al campo de batalla bajo tu control, puedes poner un contador +1/+1 sobre cada Ally que controles». Rehusar usar esta habilidad interferirá con la máquina de Turing, ya sea deteniéndola o haciendo que realice un cálculo distinto del previsto. La construcción tal como aparece en Churchill (2012) [4] funciona bajo el supuesto de que cuantos jugadores tengan la opción de hacer algo lo hagan efectivamente, pero, como indica el autor, falla sin tal supuesto. Los intentos de corregir este problema se examinan en Churchill et al. [5].

En este trabajo resolvemos el problema reformulando la construcción de manera que se utilicen exclusivamente cartas con efectos obligatorios. Además simplificamos de manera sustancial el aspecto más complicado de la construcción, el registro de la cinta, y reducimos la construcción, que implicaba cuatro jugadores, a otra que implica dos y solo impone restricciones sobre el mazo de uno de ellos, ajustándose al formato en el que Magic se juega más habitualmente en el mundo real (duelos de dos jugadores). Al igual que en los trabajos anteriores, insertaremos la máquina universal de Turing (2, 18) de Rogozhin [13].

## 3. Descripción general de la construcción

En esta sección ofrecemos una visión de conjunto de la máquina de Turing; reservamos los detalles completos para la siguiente sección.[^4] Los dos jugadores de la partida se llaman Alice y Bob.

Construir una máquina de Turing en Magic: The Gathering requiere tres elementos principales: la cinta, que codifica la computación; el controlador, que determina qué acción se debe tomar a continuación en función del estado actual y de la última celda leída; y la cabeza de lectura y escritura, que interactúa con la cinta bajo el control del controlador.

[^4]: Una explicación paso a paso de la construcción.

### 3.1. La cinta

Como las reglas de Magic: The Gathering no contienen ningún concepto de geometría o de adyacencia, resulta difícil codificar la propia cinta. Nuestra solución consiste en disponer de muchas fichas de criatura con fuerza y resistencia cuidadosamente controladas, de modo que la fuerza y resistencia de cada ficha representen la distancia a la cabeza de la máquina de Turing. La cinta a la izquierda de la posición actual de la cabeza de lectura está representada por una serie de fichas de criatura que son todas de color verde en el juego, mientras que la cinta de la derecha está representada por fichas blancas. Nuestro recuento de distancias empieza en 2, de modo que existe una ficha 2/2 que representa el espacio que se encuentra en ese momento bajo la cabeza de la máquina de Turing; una ficha verde 3/3 representa el espacio de la cinta inmediatamente a la izquierda de la cabeza de Turing, una 4/4 verde el espacio a su izquierda y así sucesivamente. La máquina universal de Turing de Rogozhin comienza con la cabeza de lectura en mitad de la cinta [13].

Para representar los símbolos de la cinta, utilizamos tipos de criatura. Seleccionamos 18 tipos de criatura de la lista de tipos de criatura de Magic que correspondan a los 18 símbolos de la máquina universal de Turing (2, 18) de Rogozhin. Podemos elegir estos tipos de criatura de forma que comiencen por letras sucesivas del alfabeto: Aetherborn, Basilisk, Cephalid, Demon, Elf, Faerie, Giant, Harpy, Illusion, Juggernaut, Kavu, Leviathan, Myr, Noggle, Orc, Pegasus, Rhino y Sliver. Por ejemplo, una ficha Aetherborn verde 5/5 representa que el primer símbolo está escrito en la tercera celda a la izquierda de la cabeza, y una ficha Sliver blanca 10/10 representa que el decimoctavo símbolo está escrito en la octava celda a la derecha de la cabeza. Todas estas fichas están controladas por Bob, salvo la de creación más reciente (el espacio que la cabeza de Turing acaba de abandonar), controlada por Alice.

### 3.2. El controlador

Las instrucciones de control de una máquina de Turing se representan mediante una tabla de proposiciones condicionales de la forma «si la máquina se encuentra en el estado $s$ y la última celda leída es el símbolo $k$, entonces hágase tal o cual cosa». Muchas cartas de Magic tienen habilidades disparadas que pueden funcionar como proposiciones condicionales. Las dos que utilizaremos son Rotlung Reanimator («Siempre que Rotlung Reanimator u otro Cleric muera, crea una ficha de criatura Zombie negra 2/2») y Xathrid Necromancer («Siempre que Xathrid Necromancer u otra criatura Human que controles muera, crea una ficha de criatura Zombie negra 2/2 girada»). Utilizaremos ambas, y la diferencia entre las fichas de criatura giradas y enderezadas contribuirá al diseño de la máquina de Turing.[^5]

Cada Rotlung Reanimator[^6] debe dispararse a partir de la lectura de un estado diferente, es decir, de la muerte de una criatura de un tipo distinto, y debe codificar un resultado diferente. Afortunadamente, Magic incluye cartas que se pueden utilizar para modificar el texto de otras cartas. La carta Artificial Evolution resulta singularmente poderosa para nuestros fines, pues dice: «Cambia el texto del hechizo o permanente objetivo sustituyendo todas las apariciones de un tipo de criatura por otro. El nuevo tipo de criatura no puede ser Wall. (Este efecto dura indefinidamente)». Así, creamos muchas copias de Rotlung Reanimator y modificamos cada una. Una carta semejante, Glamerdye, se puede utilizar para modificar las palabras que designan colores en el texto de las cartas.

De esta manera modificamos un Rotlung Reanimator lanzando dos copias de Artificial Evolution que sustituyen «Cleric» por «Aetherborn» y «Zombie» por «Sliver», y una copia de Glamerdye que sustituye «negra» por «blanca», de manera que este Rotlung Reanimator diga ahora: _«Siempre que Rotlung Reanimator u otro Aetherborn muera, crea una ficha de criatura Sliver blanca 2/2»._[^7]

Ahora este Rotlung Reanimator codifica la primera regla del programa $q_1$ de la máquina universal de Turing (2, 18): «Al leer el símbolo 1 en el estado A, escribe el símbolo 18 y desplázate hacia la izquierda». La ficha de criatura Aetherborn representa el símbolo 1, la ficha de criatura Sliver representa el símbolo 18, y el hecho de que la ficha sea blanca conduce a un procesamiento que hace que la cabeza se desplace hacia la izquierda.

De forma análoga tenemos otros diecisiete Rotlung Reanimators que codifican el resto del programa $q_1$ de [13]. En conjunto dicen:

1. _Siempre que un Aetherborn muera, crea un Sliver blanco 2/2._
2. _Siempre que un Basilisk muera, crea un Elf verde 2/2._

   _Siempre que un … muera, crea un … 2/2._

18\. _Siempre que un Sliver muera, crea un Cephalid verde 2/2._

Véase la tabla 2 del apéndice B para la codificación completa del programa.

[^5]: Véase el apéndice A.3 para información sobre girar cartas.

[^6]: Por ahora, por simplicidad, hablaremos de Rotlung Reanimator. Algunos serán en realidad Xathrid Necromancers, como se explica en la siguiente sección.

[^7]: A lo largo de este artículo, el texto modificado de las cartas está escrito en cursiva.

### 3.3. La cabeza de lectura y escritura

La operación «leer la celda actual de la cinta» se representa en el juego obligando a Alice a lanzar Infest («Todas las criaturas obtienen −2/−2 hasta el final del turno»), lo que hace que muera la única ficha con resistencia 2. Tenía un color (verde o blanco), que es irrelevante, y un tipo de criatura correspondiente al símbolo escrito en esa celda. Ese tipo de criatura es detectado por un Rotlung Reanimator, cuya habilidad disparada se emplea para ejecutar la lógica codificada en la cabeza de la máquina de Turing. Produce una nueva ficha 2/2 que contiene la información escrita en la celda que acaba de leerse.

La máquina de Turing se desplaza entonces hacia la izquierda o hacia la derecha y modifica las fichas para mantener la cinta en orden añadiendo contadores +1/+1 a todas las fichas de un lado de la cabeza y contadores −1/−1 a todas las fichas del otro lado. El desplazamiento hacia la izquierda o hacia la derecha se consigue lanzando primero Cleansing Beam («Radiancia: Cleansing Beam hace 2 puntos de daño a la criatura objetivo y a cada otra criatura que comparta un color con ella») y después Soul Snuffers («Cuando Soul Snuffers entre al campo de batalla, pon un contador −1/−1 sobre cada criatura»).

### 3.4. Incorporación de un segundo estado

Todo lo descrito hasta ahora esboza el funcionamiento de un estado de la máquina de Turing. Sin embargo, nuestra máquina de Turing requiere dos estados. Para conseguirlo, aprovechamos el cambio de fase. Un objeto con cambio de fase puede «entrar en fase» o «salir de fase», y mientras esté fuera de fase se trata como si no existiera. Podemos otorgar cambio de fase a nuestros Rotlung Reanimators mediante el encantamiento Cloak of Invisibility («La criatura encantada tiene cambio de fase y no puede ser bloqueada salvo por Walls») y crear un segundo conjunto de Rotlung Reanimators para codificar el programa $q_2$. Se otorgará también cambio de fase a ese segundo conjunto del mismo modo, y se dispondrá que ambos programas estén en oposición, con uno fuera de fase y otro en fase en todo momento. En el momento de leer la celda actual, el estado de la máquina determina qué conjunto de Rotlung Reanimators está en fase.

Los objetos con cambio de fase entran o salen de fase al comienzo del turno de su controlador, alternando de hecho entre dos estados. En consecuencia, dispondremos que el ciclo de turnos dure 4 turnos para cada jugador cuando no se produzca un cambio de estado, pero tan solo 3 turnos cuando necesitemos cambiar de estado.

## 4. La construcción completa

Ahora presentaremos la construcción completa de la máquina de Turing de Magic: The Gathering y recorreremos un paso computacional. Un paso de la computación sigue el siguiente esquema (se omiten los turnos de Bob porque no ocurre nada durante ellos):

- **T1.** Alice lanza Infest. Se produce el procesamiento de Turing: muere una ficha blanca o verde, y se crea una ficha nueva blanca o verde.
- **T2.** Alice lanza Cleansing Beam y pone dos contadores +1/+1 en el lado de la cinta del cual nos alejamos.
- **T3.** Si la máquina de Turing permanece en el mismo estado, Alice lanza Coalition Victory. Si cambia de estado, Alice lanza Soul Snuffers y pone un contador −1/−1 sobre cada criatura.
- **T4.** Si la máquina de Turing permanece en el mismo estado, este es el momento en que Alice lanza Soul Snuffers. En caso contrario comienza el siguiente paso computacional.

Una vez transcurridos los cuatro turnos, la máquina de Turing ha completado el procesamiento de un paso de la computación y pasa al siguiente.

### 4.1. Comienzo de un paso computacional y lanzamiento de hechizos

Al comienzo de un paso computacional, es el turno de Alice y esta tiene la carta Infest en la mano. Su biblioteca consta de las demás cartas que lanzará durante la computación (Cleansing Beam, Coalition Victory y Soul Snuffers, en ese orden). Tanto la mano como la biblioteca de Bob están vacías. La máquina de Turing está en su estado inicial y la cinta ya ha sido inicializada.

Al comienzo de cada uno de los turnos de Alice, esta tiene una carta en la mano. Está obligada a lanzarla porque Bob controla Wild Evocation, que dice: «Al comienzo del mantenimiento de cada jugador, ese jugador muestra una carta al azar de su mano. Si es una carta de tierra, el jugador la pone en el campo de batalla. En caso contrario, el jugador la lanza sin pagar su coste de maná si puede hacerlo». Cuando la carta se resuelve, normalmente se pondría en su cementerio, pero Alice está encantada por Wheel of Sun and Moon («Encantar jugador. Si una carta fuera a ponerse en el cementerio del jugador encantado desde cualquier lugar, en vez de ello se muestra esa carta y se pone en el fondo de la biblioteca de ese jugador»), lo que hace que se coloque en el fondo de su biblioteca, permitiéndole robarla de nuevo más adelante y manteniendo en orden las cartas que debe lanzar. Tras su paso de mantenimiento, Alice pasa a su paso de robar y roba la carta que lanzará el siguiente turno.

Alice no tiene elección alguna durante este proceso: controla una tierra, pero permanece girada permanentemente debido a Choke («Las Islands no se enderezan durante los pasos de enderezar de sus controladores»), de modo que no puede lanzar ninguno de los hechizos que roba salvo mediante la habilidad de Wild Evocation. Ninguno de los jugadores puede atacar porque ambos controlan un Blazing Archon («Las criaturas no pueden atacarte»).

Bob no tiene cartas en la mano y controla Recycle, que dice (en parte) «Sáltate tu paso de robar». Esto impide que Bob pierda por robar de una biblioteca vacía.

### 4.2. Lectura de la celda actual

En el primer turno del ciclo, Alice se ve obligada a lanzar Infest («Todas las criaturas obtienen −2/−2 hasta el final del turno»). Esto mata a una criatura: la ficha de la cinta situada en la posición de la cabeza de lectura actual, controlada por Bob. Esto hará que se dispare la habilidad de exactamente una criatura de Bob: un Rotlung Reanimator o un Xathrid Necromancer. Cuál de ellos se dispare depende del tipo de criatura de la ficha y del estado actual de la máquina, en correspondencia con la regla apropiada de la definición de la máquina universal de Turing (2, 18). Este Reanimator o Necromancer creará una nueva ficha 2/2 que sustituya a la que murió. El tipo de criatura de la nueva ficha representa el símbolo que debe escribirse en la celda actual, y su color indica la dirección en que debe desplazarse la máquina: blanco para la izquierda o verde para la derecha.

Alice controla Illusory Gains, un Aura que dice «Controlas la criatura encantada. Siempre que una criatura entre al campo de batalla bajo el control de un oponente, anexa Illusory Gains a esa criatura». Cada vez que uno de los Rotlung Reanimators o Xathrid Necromancers de Bob crea una ficha nueva, se dispara Illusory Gains, otorgando a Alice el control de la ficha más reciente de la cinta y devolviendo a Bob el control de la ficha anterior. Así, en cualquier momento Bob controla toda la cinta salvo el símbolo escrito más recientemente, que controla Alice.

### 4.3. Desplazamiento hacia la izquierda o la derecha

Si la nueva ficha es blanca, la máquina de Turing debe desplazarse hacia la izquierda. Para ello necesitamos realizar dos acciones: poner un contador +1/+1 sobre todas las criaturas blancas (alejar la cinta del blanco) y poner un contador −1/−1 sobre todas las criaturas verdes (acercar la cinta al verde). Lo reformulamos de la siguiente manera: poner dos contadores +1/+1 sobre todas las criaturas blancas, y poner un contador −1/−1 sobre todas las criaturas.

En el segundo turno de Alice, lanza Cleansing Beam, que dice «Cleansing Beam hace 2 puntos de daño a la criatura objetivo y a todas las demás criaturas que compartan un color con ella». Bob controla Privileged Position («Los otros permanentes que controlas tienen antimaleficio. (No pueden ser objetivo de hechizos o habilidades que controlen tus oponentes)»), por lo que ninguna de las criaturas de Bob es un objetivo legal. Alice controla algunas criaturas además de la ficha de la cinta, pero a todas ellas se les ha otorgado el tipo de criatura Assembly-Worker mediante una Olivia Voldaren modificada, y Alice controla un Steely Resolve que nombra Assembly-Worker («Las criaturas del tipo elegido tienen velo. (No pueden ser objetivo de hechizos o habilidades)»). De esta forma el único objetivo legal de Cleansing Beam es la única ficha de la cinta que Alice controla gracias a su Illusory Gains.

Recuérdese que esta ficha es blanca si nos desplazamos hacia la izquierda, o verde si lo hacemos hacia la derecha. Cleansing Beam está a punto de hacer 2 puntos de daño a cada criatura blanca si nos desplazamos hacia la izquierda, o a cada criatura verde si nos desplazamos hacia la derecha. Alice y Bob controlan cada uno una copia de Vigor («Si se fuera a hacer daño a otra criatura que controlas, prevén ese daño. Pon un contador +1/+1 sobre esa criatura por cada punto de daño prevenido de este modo»), de modo que Cleansing Beam acaba poniendo dos contadores +1/+1 sobre cada criatura blanca o bien sobre cada criatura verde.

En el último turno del ciclo, Alice lanza Soul Snuffers, una criatura negra 3/3 que dice «Cuando Soul Snuffers entre al campo de batalla, pon un contador −1/−1 sobre cada criatura». Hay dos copias de Dread of Night modificadas para que cada una diga _«Las criaturas negras obtienen −1/−1»_, lo que significa que la habilidad disparada de Soul Snuffers lo matará a él mismo, además de reducir a todas las demás criaturas. Las criaturas que componen la cinta ya han recibido, o bien un solo contador −1/−1, o bien dos contadores +1/+1 y un contador −1/−1.

Para asegurarnos de que las criaturas que proporcionan la infraestructura (como Rotlung Reanimator) no mueran a causa de la sucesión de contadores −1/−1 en cada paso computacional, disponemos que tengan también los colores de juego verde, blanco, rojo y negro, utilizando Prismatic Lace, «El permanente objetivo se convierte en el color o los colores de tu elección. (Este efecto dura indefinidamente)». En consecuencia, en cada ciclo Cleansing Beam pondrá dos contadores +1/+1 sobre ellas, aumentándolas más deprisa de lo que los contadores −1/−1 las reducen. Esto se aplica a cada criatura salvo el propio Vigor; para impedir que el Vigor de cada jugador disminuya, hay un Fungus Sliver modificado para que diga _«Todas las criaturas Incarnation tienen “Siempre que se haga daño a esta criatura, pon un contador +1/+1 sobre ella”»_.

### 4.4. Cambio de estado

La instrucción de cambiar de estado se trata reemplazando siete de los Rotlung Reanimators de Bob por Xathrid Necromancer. Estas dos cartas tienen un texto muy parecido, excepto en que Xathrid Necromancer solo detecta la muerte de las criaturas de Bob (esto no es un problema, puesto que la celda activa de la cinta siempre está controlada por Bob) y en que Xathrid Necromancer crea su ficha girada.

Por ejemplo, cuando el programa $q_1$ (estado A) detecta el símbolo 1, escribe el símbolo 18, se desplaza hacia la izquierda y permanece en el estado A. Esto está representado por un Rotlung Reanimator con cambio de fase bajo el control de Bob que dice _«Siempre que Rotlung Reanimator u otro Aetherborn muera, crea una ficha de criatura Sliver blanca 2/2»_.

Por el contrario, cuando el programa $q_1$ detecta el símbolo 11, escribe el símbolo 12, se desplaza hacia la izquierda y cambia al estado B. Esto está representado por un Xathrid Necromancer con cambio de fase bajo el control de Bob que dice _«Siempre que Xathrid Necromancer u otra criatura Kavu que controles muera, crea una ficha de criatura Leviathan blanca 2/2 girada»_.

En ambos casos, esta ficha se crea bajo el control de Bob en el turno T1, pero se dispara Illusory Gains de Alice y le otorga su control. En caso de que esté girada, ello significa que al comienzo del turno T2 se enderezará. Esto hace que se dispare Mesmeric Orb de Alice («Siempre que un permanente se enderece, el controlador de ese permanente pone la primera carta de su biblioteca en su cementerio») y que esa habilidad se ponga en la pila simultáneamente con la habilidad disparada de Wild Evocation de Bob (pues ningún jugador recibe prioridad durante el paso de enderezar). Alice es la jugadora activa, por lo que la habilidad disparada de Alice se pone primero en la pila y después la de Bob [16]. Esto garantiza que la habilidad disparada de Wild Evocation se resuelva, obligando a Alice a lanzar y resolver Cleansing Beam, antes de que se resuelva la habilidad disparada de Mesmeric Orb.

Cuando la habilidad disparada de Mesmeric Orb se resuelve, intenta poner la Coalition Victory que está en la parte superior de la biblioteca de Alice en su cementerio. Wheel of Sun and Moon modifica este evento para poner Coalition Victory en el fondo de su biblioteca, justo debajo de Cleansing Beam, que acaba de resolverse.

Una vez resueltas todas estas habilidades disparadas, Alice pasa a su paso de robar. Cuando el estado no cambia, en este punto robará Coalition Victory, pero cuando el estado cambia, esa carta se omite y pasa a robar Soul Snuffers.

El resultado neto de esto es que el paso de computación dura 3 turnos para cada jugador cuando el estado cambia, pero 4 turnos para cada jugador cuando el estado no cambia. Durante la operación normal de 4 turnos, los Reanimators y Necromancers con cambio de fase de Bob entrarán en fase dos veces y saldrán de fase dos veces, y estarán en el mismo estado en el turno T1 de un ciclo que en el turno T1 del anterior. Pero al cambiar de estado, habrán cambiado de fase en el turno T1 del ciclo siguiente, con lo que cambia el estado de la máquina de Turing.

### 4.5. Agotamiento de la cinta

La cinta de Turing se puede inicializar con cualquier longitud deseada antes de comenzar el procesamiento. Pero es preferible permitir que la máquina se ejecute sobre una cinta infinita simulada: en otras palabras, suponer que cualquier espacio de cinta no inicializado contiene el símbolo 3 (el símbolo en blanco de la máquina universal de Turing (2, 18)), representado por el tipo de criatura Cephalid. Esto se consigue marcando los extremos de la cinta actualmente inicializada con dos fichas especiales, un Lhurgoyf verde y una Rat blanca.

Supongamos que hemos agotado toda la cinta inicializada a la izquierda. Esto significa que el lanzamiento de Infest en el turno T1 mata al Lhurgoyf, en lugar de a uno de los tipos normales de la cinta. Esto no dispara de manera directa ninguna de las habilidades de los Reanimators/Necromancers normales. En cambio, Bob tiene otro Rotlung Reanimator modificado para que diga _«Siempre que Rotlung Reanimator u otro Lhurgoyf muera, crea una ficha de criatura Lhurgoyf verde 2/2»_, y Alice tiene un Rotlung Reanimator modificado para que diga _«Siempre que Rotlung Reanimator u otro Lhurgoyf muera, crea una ficha de criatura Cephalid negra 2/2»_. La habilidad disparada de Bob se resolverá primero, y después la de Alice.

En primer lugar, la habilidad disparada del Reanimator de Bob crea un nuevo Lhurgoyf justo a la izquierda de la cabeza actual. (Illusory Gains de Alice se dispara y le otorga el control de este nuevo Lhurgoyf, pero esto cambiará pronto). Tenemos una copia de Shared Triumph configurada para Lhurgoyf («Las criaturas del tipo elegido obtienen +1/+1»), por lo que esta ficha entra como 3/3.

En segundo lugar, la habilidad disparada del Reanimator de Alice crea ahora un Cephalid negro 2/2 bajo el control de Alice. Las mismas dos copias de Dread of Night de antes dan −2/−2 a todas las criaturas negras, de modo que el Cephalid negro entra como 0/0 y muere inmediatamente.

La muerte de este Cephalid dispara la habilidad de uno de los Rotlung Reanimators normales de Bob, como si se hubiera leído una celda de la cinta que contenía el símbolo 3: se crea una nueva ficha 2/2 e Illusory Gains se mueve a ella. La ficha Lhurgoyf verde que sirve de marcador del extremo de la cinta se ha vuelto a crear un paso más a la izquierda.

La situación de la Rat blanca que representa el extremo derecho de la cinta es exactamente equivalente. Bob tiene un Rotlung Reanimator modificado para que diga _«Siempre que Rotlung Reanimator u otra Rat muera, crea una ficha de criatura Rat blanca 2/2»_; Alice tiene un Rotlung Reanimator modificado para que diga _«Siempre que Rotlung Reanimator u otra Rat muera, crea una ficha de criatura Cephalid negra 2/2»_; y tenemos otro Shared Triumph configurado para Rat. Este algoritmo sería un poco más complejo si leer el símbolo 3 pudiera causar un cambio de estado en la máquina universal de Turing (2, 18), pero afortunadamente no puede hacerlo.

### 4.6. Parada

Elegimos codificar la parada haciendo que Alice gane la partida. Cuando la máquina de Turing no cambia de estado, Alice lanza la carta Coalition Victory en su tercer turno. Dice: «Ganas la partida si controlas una tierra de cada tipo de tierra básica y una criatura de cada color». Por lo general esto no produce ningún resultado porque no controla criaturas azules (se ha utilizado Prismatic Lace para darle criaturas de todos los otros colores). Sí controla, sin embargo, una tierra y Prismatic Omen, que dice «Las tierras que controlas son de todos los tipos de tierra básica además de sus otros tipos».

Cuando se lee el símbolo de parada (símbolo 17 en el estado A), el Reanimator con cambio de fase correspondiente de Bob dice _«Siempre que Rotlung Reanimator u otro Rhino muera, crea una ficha de criatura Assassin azul 2/2»_. Illusory Gains de Alice toma el control de esta ficha Assassin de la manera habitual en el turno T1. Ahora cumple la condición de Coalition Victory cuando la lanza en el turno T3, y gana la partida. Como un Rotlung Reanimator crea la ficha, esta estará enderezada, por lo que Alice no se verá obligada a descartar Coalition Victory.

Si, de hecho, la máquina codificada no se detiene, la partida ha entrado en un bucle infinito determinista del que no puede salirse, especificado como empate por la regla 104.4b [16].

## 5. Discusión

La construcción de la sección anterior establece el teorema 1: determinar el resultado de una partida de Magic: The Gathering en la que todas las jugadas restantes son forzosas es indecidible. Como determinar la existencia de una jugada ganadora no es más difícil que jugar de forma óptima, esto demuestra también que jugar de forma óptima a Magic es al menos tan difícil como el problema de la parada.

La complejidad completa del juego estratégico óptimo sigue siendo una cuestión abierta, como también lo son otros muchos aspectos computacionales de Magic. Por ejemplo, en ciertos estados del tablero de Magic, un jugador parece disponer de infinitas jugadas. La existencia o no de una partida de Magic en el mundo real en la que el jugador disponga de infinitas jugadas diferentes de manera significativa puede repercutir en nuestro modo de entender y modelar los juegos como forma de computación. Hasta donde sabemos, ninguno de los modelos computacionales de juegos existentes admite juegos con infinitas jugadas posibles desde un estado dado del tablero.

### 5.1. Consecuencias para las teorías computacionales de los juegos

Esta construcción demuestra que Magic: The Gathering es el juego del mundo real de mayor complejidad computacional conocido en la bibliografía, pero plantea además varias cuestiones fundamentales acerca de los juegos como forma de computación. Algunos autores, como Demaine y Hearn [8], han buscado un marco formal para modelar juegos estrictamente sub-Turing. A diferencia de los juegos de mundo abierto y no estratégicos en los que se habían construido antes máquinas de Turing, Magic: The Gathering es inequívocamente un juego estratégico de dos jugadores, como los que tales modelos intentan representar. Por tanto, este resultado demuestra que cualquier modelo sub-Turing es necesariamente insuficiente para abarcar todos los juegos de estrategia. Muy al contrario, parece probable que para explicar Magic fuera necesario un modelo de juegos super-Turing. Las extensiones ingenuas de la lógica de restricciones de Demaine y Hearn para permitir memoria ilimitada parecen carecer de sentido, aunque es posible que un enfoque ingenioso tuviese éxito.

**Problema abierto 3.** ¿Existe una generalización de la lógica de restricciones que explique la complejidad computacional de Magic: The Gathering?

Aunque el problema de la parada es reducible a nuestra construcción, el hecho de que incluso evaluar un tablero sea no computable sugiere con fuerza que la complejidad del juego estratégico es mayor. En particular, conjeturamos:

**Conjetura 4.** Jugar de forma óptima a Magic: The Gathering es al menos tan difícil como $\varnothing^{(\omega)}$.

Determinar si puede existir o no un juego del mundo real cuya complejidad computacional sea estrictamente mayor que $\varnothing^{(\omega)}$ es una cuestión interesante tanto en el plano matemático como en el filosófico. Si no fuera posible, esta conjetura implicaría que Magic: The Gathering es tan difícil como puede serlo un juego del mundo real.

### 5.2. Jugabilidad y legalidad en el mundo real

Aunque disponer correctamente el estado de tablero necesario entraña dificultades prácticas, como quedarse sin espacio en la mesa, un jugador suficientemente tenaz podría preparar y ejecutar esta construcción en una partida real de torneo de Magic: The Gathering. La tabla 3 del apéndice B presenta un ejemplo de mazo de 60 cartas capaz de ejecutar esta construcción en el primer turno de la partida y que es válido en el formato competitivo Legacy.

Con el robo correcto, el mazo utiliza Ancient Tomb («Girar: añade dos manás incoloros a tu reserva de maná. Ancient Tomb te hace 2 puntos de daño») y tres Lotus Petals («Girar, sacrifica Lotus Petal: añade un maná de cualquier color a tu reserva de maná. Juega esta habilidad como una fuente de maná») para jugar Grim Monolith («Grim Monolith no se endereza durante tu fase de enderezar. T: añade tres manás incoloros a tu reserva de maná. Juega esta habilidad como una fuente de maná») y Power Artifact («Encantamiento - Aura. Encantar artefacto. Cuesta menos activar las habilidades activadas del artefacto encantado. Este efecto no puede reducir la cantidad de maná que cuesta activar una habilidad a menos de un maná») y generar maná incoloro ilimitado. En ese momento Staff of Domination («5, girar: roba una carta») roba el resto del mazo y Gemstone Array («2: pon un contador de carga sobre Gemstone Array. Remueve un contador de carga de Gemstone Array: añade un maná de cualquier color») genera maná de color ilimitado. El mazo lanza de inmediato la mayoría de los permanentes, y utiliza Stolen Identity («Crea una ficha que sea una copia del artefacto o criatura objetivo») para hacer copias en forma de ficha de aquellos (utilizando primero Memnarch («1UU: el permanente objetivo se convierte en un artefacto además de sus otros tipos») sobre los encantamientos como Cloak of Invisibility). La cinta se inicializa con Riptide Replicator («En cuanto Riptide Replicator entre al campo de batalla, elige un color y un tipo de criatura. Riptide Replicator entra al campo de batalla con X contadores de carga sobre él. 4, girar: crea una ficha de criatura X/X del color y tipo elegidos, donde X es la cantidad de contadores de carga sobre Riptide Replicator») y Capsize («Recuperar 3. Regresa el permanente objetivo a la mano de su propietario»); Reito Lanturn [sic] («3: pon la carta objetivo de un cementerio en el fondo de la biblioteca de su propietario») permite el lanzamiento repetido de las cartas que modifican texto; Reality Ripple («El artefacto, criatura o tierra objetivo sale de fase») establece la fase de los Rotlung Reanimators; y Donate («El jugador objetivo gana el control del permanente objetivo que controlas») entrega a Bob la mayor parte de los permanentes. Una vez dispuesto el tablero, Reito Lantern se emplea también para colocar la biblioteca de Alice en el orden correcto. Finalmente se lanza Steely Resolve («En cuanto Steely Resolve entre al campo de batalla, elige un tipo de criatura. Las criaturas del tipo elegido tienen velo») y después se utilizan Karn Liberated y Capsize para exiliar todos los permanentes de la preparación y todas las cartas de las manos de ambos jugadores, de manera que ninguno pueda interferir en el funcionamiento de la máquina de Turing.

Además de las Reglas Completas [16], las partidas en torneos oficiales de Magic: The Gathering están regidas también por las Reglas de Torneo [17]. Algunas de estas reglas, en particular las relativas al juego lento, pueden afectar a la capacidad de una persona para ejecutar con éxito la combinación, debido a la preocupación por la gran cantidad de tiempo que supondría mover manualmente las fichas para simular una computación de una máquina de Turing. Esto no constituiría una preocupación para dos agentes con una capacidad computacional suficientemente elevada, puesto que las Reglas de Torneo proporcionan también un mecanismo denominado «atajos» gracias al cual los jugadores pueden omitir la ejecución de bucles laboriosos si ambos están de acuerdo en el estado del juego al principio y al final del atajo.

## 6. Conclusión

Hemos presentado una metodología para insertar la máquina universal de Turing (2, 18) de Rogozhin en una partida de Magic: The Gathering con dos jugadores. En consecuencia, hemos demostrado que identificar el resultado de una partida de Magic en la que todas las jugadas son forzosas durante el resto de la partida es indecidible. Además de resolver un problema abierto pendiente desde hace una década, en el proceso de alcanzar nuestro resultado hemos demostrado que Magic: The Gathering no satisface los supuestos que los informáticos adoptan normalmente al modelar juegos. Conjeturamos que jugar óptimamente a Magic es mucho más difícil de lo que implica únicamente este resultado, y dejamos para futuras investigaciones la verdadera complejidad de Magic y su conciliación con las teorías existentes de los juegos.

## Referencias

1. David Auger y Oliver Teytaud. The frontier of decidability in partially observable recursive games. International Journal of Foundations of Computer Science, 2012.
2. Stella Biderman y Bjørn Kjos-Hanssen. Non-comparable natural numbers. Theoretical Computer Science Stack Exchange, 2018. URL: https://cstheory.stackexchange.com/q/41384 (versión: 2018-08-16).
3. Krishnendu Chatterjee y Rasmus Ibsen-Jensen. The complexity of deciding legality of a single step of Magic: The Gathering. En 22nd European Conference on Artificial Intelligence, 2016.
4. Alex Churchill. Magic: The Gathering is Turing complete v5, 2012. URL: https://www.toothycat.net/~hologram/Turing/.
5. Alex Churchill et al. Magic is Turing complete (the Turing machine combo), 2014. URL: http://tinyurl.com/pv3n2lg.
6. Michael J. Coulombe y Jayson Lynch. Cooperating in video games? Impossible! Undecidability of team multiplayer games. En 9th International Conference on Fun with Algorithms, 2018.
7. Erik D. Demaine y Robert A. Hearn. Playing games with algorithms: algorithmic combinatorial game theory. En 26th Symp. on Mathematical Foundations in Computer Science, págs. 18–32, 2001.
8. Erik D. Demaine y Robert A. Hearn. Constraint logic: A uniform framework for modeling computation as games. En 2008 23rd Annual IEEE Conference on Computational Complexity, págs. 149–162, 2008.
9. Erik D. Demaine y Robert A. Hearn. Games, Puzzles, and Computation. CRC Press, 2009.
10. Alexander Esche. Mathematical Programming and Magic: The Gathering. Tesis doctoral, Northern Illinois University, 2018.
11. Eugenio Fortanely. Comunicación personal, 2018.
12. H. G. Rice. Classes of recursively enumerable sets and their decision problems. Trans. Amer. Math. Soc., 74:358–366, 1953.
13. Yurii Rogozhin. Small universal Turing machines. Theoretical Computer Science, 168(2):215–240, 1996.
14. Colin D. Ward y Peter I. Cowling. Monte Carlo search applied to card selection in Magic: The Gathering. En CIG’09 Proceedings of the 5th international conference on Computational Intelligence and Games, págs. 9–16, 2009.
15. Colin D. Ward, Peter I. Cowling y Edward J. Powley. Ensemble determinization in Monte Carlo tree search for the imperfect information card game Magic: The Gathering. En IEEE Transactions on Computational Intelligence and AI in Games, volumen 4, 2012.
16. Wizards of the Coast. Magic: The Gathering comprehensive rules, agosto de 2018. URL: https://magic.wizards.com/en/game-info/gameplay/rules-and-formats/rules.
17. Wizards of the Coast. Magic: The Gathering tournament rules, agosto de 2018. URL: https://wpn.wizards.com/sites/wpn/files/attachements/mtg_mtr_21jan19_en.pdf.

## A. Cómo jugar a Magic: The Gathering

En esta sección ofrecemos una breve descripción general del juego y de sus reglas, centrada en lo que se necesita para comprender la construcción de la máquina de Turing. El documento completo de las Reglas Completas de Magic: The Gathering [16] contiene más de 200 páginas de texto, y exponerlas en detalle queda fuera del alcance de este artículo.

### A.1. Introducción a Magic

Magic: The Gathering es un juego de cartas de mesa sobre combates mágicos. Cada jugador trae su propio mazo de cartas que ha elegido, denominado biblioteca. En su turno, el jugador juega cartas para lanzar hechizos, invocar criaturas y utilizar habilidades de las cartas que ya ha jugado. Cuando las criaturas mueren o cuando se emplean efectos de un solo uso, esas cartas se colocan en una pila de descartes llamada cementerio. Cada jugador comienza con 20 puntos de vida y, una vez agotados, ese jugador pierde la partida; la principal manera de reducir el total de vidas del oponente es atacar con criaturas. Un jugador puede perder también la partida si intenta robar de una biblioteca en la que no queden cartas.

Las cartas tienen diversos tipos. Entre los tipos de cartas se encuentran los siguientes:

1. **Criatura.** Las cartas de criatura son permanentes, es decir, se juegan en la mesa (el campo de batalla) y permanecen en juego. Las criaturas tienen dos valores importantes: su fuerza, que representa cuánto daño pueden hacer en combate, y su resistencia, que representa cuánta salud tienen o cuán lejos están de morir. En la notación estándar de estos valores se utiliza una barra: una criatura 3/2 tiene fuerza 3 y resistencia 2. Si la resistencia de una criatura llega a ser cero o menor, dicha criatura muere y se pone en el cementerio.
2. **Artefacto y encantamiento.** Son también permanentes. No participan en combate, pero tienen habilidades que afectan a jugadores u otros permanentes. Algunos encantamientos son Auras: se anexan a otro permanente o jugador y tienen un efecto sobre ese permanente o jugador. Existen diferencias menores entre los artefactos y los encantamientos, pero no son pertinentes para nuestra construcción.
3. **Instantáneo y conjuro.** Son cartas que tienen un efecto de un solo uso y después se ponen inmediatamente en el cementerio. Pueden provocar efectos que duren hasta el final del turno o que duren indefinidamente.
4. **Tierra.** Las cartas de tierra permanecen en el campo de batalla. Por lo general proporcionan el recurso conocido como maná, que se emplea para jugar otras cartas. En nuestra construcción tenemos una carta de tierra, pero nos aseguramos de que su controlador no pueda activar su habilidad.

Algunas cartas tienen subtipos además de tipos. Aura es un ejemplo de subtipo de encantamiento. Todas las criaturas tienen subtipos llamados tipos de criatura, como Goblin o Wizard, que designan su raza o clase; dichos tipos de criatura se utilizan de formas diversas a lo largo de la construcción, en particular para llevar un registro de los símbolos escritos en la cinta de Turing.

### A.2. Fichas

Algunos efectos pueden crear fichas en el campo de batalla, que también son permanentes. Esto es crucial para la construcción de una cinta de Turing de millones de celdas potenciales con una cantidad acotada de cartas. Las fichas pueden ser criaturas, por lo general sin habilidades, o pueden ser copias de otros permanentes, como encantamientos o artefactos. A menos que un efecto especifique otra cosa, las fichas se tratan exactamente igual que las cartas del mismo tipo mientras estén en el campo de batalla.

Las fichas solo pueden existir en el campo de batalla: si en algún momento lo abandonan, dejan de existir. Si muere una ficha de criatura, abandona el campo de batalla y pasa al cementerio (disparando cualquier efecto que observe esas condiciones, como el de Rotlung Reanimator). Sin embargo, no continúa existiendo en el cementerio.

### A.3. Girar

«Girar» es una mecánica fundamental de Magic: The Gathering, habitualmente representada mediante un giro de la carta de 90 grados. La condición de estar girado es binaria: un permanente está girado o enderezado. Al comienzo del turno de cada jugador, lo primero que hace es enderezar todos los permanentes girados que controla. Aunque hay diversas formas en que los permanentes pueden llegar a estar girados (algunas de las cuales se emplean para preparar el dispositivo), durante el funcionamiento de la máquina de Turing de Magic los permanentes nunca pasan a estar girados. Las fichas se crearán bien en estado girado, bien en estado enderezado, y la diferencia entre las fichas giradas y enderezadas controlará el estado de la máquina de Turing de Magic mediante el control del cambio de fase.

### A.4. Modificación del texto y de los tipos de carta

La construcción de la máquina de Turing solo es posible porque ciertas cartas de Magic permiten modificar el texto de otras cartas para cambiar colores o tipos de criatura. La carta Artificial Evolution dice «Cambia el texto del hechizo o permanente objetivo sustituyendo todas las apariciones de un tipo de criatura por otro. El nuevo tipo de criatura no puede ser Wall. (Este efecto dura indefinidamente)». Esta carta resulta vital para la construcción, más que cualquier otra.

También es crucial una de varias cartas como Glamerdye, que dicen «Cambia el texto del hechizo o permanente objetivo sustituyendo todas las apariciones de una palabra que designa un color por otra». De modo análogo, podemos cambiar el color de un permanente con Prismatic Lace («El permanente objetivo se convierte en el color o los colores de tu elección»).

Por ejemplo, la carta Rotlung Reanimator dice «Siempre que Rotlung Reanimator u otro Cleric muera, crea una ficha de criatura Zombie negra 2/2». Lanzando dos copias de Artificial Evolution que sustituyen «Cleric» por «Aetherborn» y «Zombie» por «Sliver», y una copia de Glamerdye que sustituye «negra» por «blanca», podemos cambiar Rotlung Reanimator para que diga en su lugar _«Siempre que Rotlung Reanimator u otro Aetherborn muera, crea una ficha de criatura Sliver blanca 2/2»_. Esto nos permite utilizar tipos de criatura para llevar un registro de valores durante toda la computación, matar fichas de criatura con tipos particulares y utilizar Rotlung Reanimator como una puerta lógica condicional.

Es útil añadir tipos de criatura adicionales a algunas criaturas sin cambiar su cuadro de texto: esto puede conseguirse mediante Olivia Voldaren, que tiene la habilidad «Olivia Voldaren hace 1 punto de daño a otra criatura objetivo. Esa criatura se convierte en Vampire además de sus otros tipos». Utilizamos Artificial Evolution para modificar Olivia Voldaren para que añada el tipo de criatura «Assembly-Worker» en lugar de «Vampire»: utilizaremos el tipo Assembly-Worker para designar las criaturas de infraestructura, a las cuales se impedirá que sean objetivo de hechizos.

Debe observarse que todas estas modificaciones solo persisten mientras el permanente permanezca en el campo de batalla. Si un permanente modificado cambia de zona, por ejemplo, al ir al cementerio o a la biblioteca, estas modificaciones se pierden. Esto significa que no podemos modificar las cartas que la máquina juega desde las manos de los jugadores; necesitamos trabajar con su texto tal como está impreso.

### A.5. Habilidades y pila

Existen muchos tipos distintos de habilidades que pueden tener las cartas de Magic: The Gathering. Las reglas relativas al uso de habilidades se vuelven bastante complicadas, pero son cruciales para comprender los mecanismos de las construcciones de este artículo. En esta sección nos limitamos a explicar el mínimo imprescindible para comprender la construcción.

Nuestra construcción atañe principalmente a las habilidades estáticas y a las habilidades disparadas. Las habilidades estáticas son habilidades que están «siempre activas» y modifican las reglas generales del juego. Por ejemplo, Dread of Night dice «Las criaturas blancas obtienen −1/−1». Esta es una habilidad estática del permanente Dread of Night, que afecta a todas las criaturas blancas y reduce en 1 tanto su fuerza como su resistencia.

Las habilidades disparadas comienzan por alguna de las expresiones «Cuando», «Siempre que» o «Al». Rotlung Reanimator tiene una habilidad disparada que dice «Siempre que Rotlung Reanimator u otro Cleric muera, crea una ficha de criatura Zombie negra 2/2». Mediante Rotlung Reanimator realizaremos muchas de las funciones de la máquina de Turing. Es una criatura con dos subtipos: Zombie y Cleric.

Siempre que se lance un hechizo o se active o dispare una habilidad, primero se coloca en una zona de espera conocida como la pila. Cuando hay un hechizo o habilidad en la pila, los demás jugadores pueden añadir hechizos o habilidades adicionales a la pila antes de que se resuelva el efecto (surta efecto). La pila de Magic funciona exactamente como la estructura de datos del mismo nombre: el hechizo o habilidad que se puso primero en la pila se ejecuta en último lugar y el hechizo o habilidad que se puso en último lugar se ejecuta primero.

El jugador al que le corresponde el turno es siempre el primero en recibir prioridad, esto es, permiso para añadir nuevos hechizos o habilidades a la pila, seguido del otro jugador. Una vez que ambos jugadores deciden no utilizar su prioridad para poner un hechizo o habilidad en la pila, se extrae y se resuelve el efecto de la parte superior de la pila.

En ocasiones, dos habilidades disparadas intentarán ponerse en la pila al mismo tiempo. En este caso, el orden viene determinado por el orden Jugador Activo, Jugador No Activo (JANA; APNAP en inglés). El jugador activo es aquel cuyo turno transcurre. Como este es el orden en el que los hechizos y habilidades se ponen en la pila, se resolverán en orden inverso (de manera que la habilidad del jugador no activo se resuelve primero). Si ambos efectos están controlados por el mismo jugador, ese jugador debe elegir el orden en que se colocan en la pila. Esto supone una limitación importante en toda la construcción, puesto que pretendemos eliminar todas las elecciones de los jugadores, por lo que no podemos permitir que un jugador controle dos efectos que se disparen simultáneamente.

Aunque es probable que sea posible simular una máquina de Turing utilizando directamente la pila, nuestra construcción opta por otro rumbo.

### A.6. Cambio de fase

El cambio de fase es una habilidad inusual de algunas cartas de Magic: The Gathering que es crucial para nuestra construcción. Permite tratar a una criatura como si no existiese (en particular, sus habilidades disparadas no se dispararán), pero permanece en el campo de batalla, de manera que subsisten las modificaciones de su texto mediante Artificial Evolution. Los permanentes con cambio de fase alternan entre dos estados cada vez que comienza el turno de su controlador: al comienzo mismo del turno de un jugador, todos sus permanentes en fase con cambio de fase «salen de fase» (dejan temporalmente de existir) y todos sus permanentes fuera de fase «entran en fase» (vuelven a existir).

### A.7. Contadores

Existen muchos efectos que pueden cambiar la fuerza y resistencia de las criaturas. Algunos son temporales y duran hasta el final del turno, mientras que otros son permanentes. Los cambios permanentes se indican mediante contadores colocados sobre las criaturas. En nuestra construcción utilizaremos contadores +1/+1 y −1/−1. Los contadores +1/+1 aumentan en 1 tanto la fuerza como la resistencia de una criatura, mientras que los contadores −1/−1 las disminuyen. Los pares de contadores +1/+1 y −1/−1 de una misma criatura se anulan mutuamente.

### A.8. Estructura de un turno

El juego de Magic: The Gathering consiste en que los jugadores se alternan los turnos. Cada turno se divide en fases, y cada fase se divide en pasos, como el paso de mantenimiento. Muchas cartas de Magic dicen algo como «Al comienzo de tu mantenimiento…» o «Al comienzo del paso de robar de cada jugador…». Al comienzo de cada paso y fase, siempre se comprueba en primer lugar si existen tales habilidades y se ponen en la pila. Durante cada una de estas fases existe la opción de lanzar hechizos y activar habilidades, pero algunas contienen además acciones de juego que los jugadores deben realizar una vez resueltos todos los efectos pertinentes.

La primera fase de cada turno es la fase inicial, que consta del paso de enderezar, el paso de mantenimiento y el paso de robar. Durante el paso de enderezar los jugadores ejecutan primero cualquier efecto de cambio de fase y después enderezan todos los permanentes que controlan. No hay acciones de juego durante el paso de mantenimiento y durante el paso de robar el jugador activo roba una carta. La mayor parte de la actividad de la máquina de Turing tiene lugar en la fase inicial.

La segunda fase es la primera fase principal, donde transcurre la mayor parte del juego durante una partida normal, aunque no ocurre nada en la máquina de Turing. La tercera fase es la fase de combate, donde se produce el combate, pero no se utiliza en nuestra construcción. Tampoco haremos que suceda nada pertinente en la cuarta fase (la segunda fase principal), y solo habrá efectos mínimos durante la fase final.

## B. Tablas

**Tabla 1.** Estado del juego cuando comienza la máquina universal de Turing (2, 18).

| Carta | Controlador | Texto modificado / detalles |
|---|---|---|
| 29 Rotlung Reanimator | Bob | Véase la tabla 2 |
| 7 Xathrid Necromancer | Bob | Véase la tabla 2 |
| 29 Cloak of Invisibility | Alice | Anexadas a Rotlung Reanimator |
| 7 Cloak of Invisibility | Alice | Anexadas a Xathrid Necromancer |
| Wheel of Sun and Moon | Alice | Anexada a Alice |
| Illusory Gains | Alice | Anexada a la última ficha de la cinta |
| Steely Resolve | Alice | Assembly-Worker |
| 2 Dread of Night | Alice | Negro |
| Fungus Sliver | Alice | Incarnation |
| Rotlung Reanimator | Alice | Lhurgoyf, negro, Cephalid |
| Rotlung Reanimator | Bob | Lhurgoyf, verde, Lhurgoyf |
| Shared Triumph | Alice | Lhurgoyf |
| Rotlung Reanimator | Alice | Rat, negro, Cephalid |
| Rotlung Reanimator | Bob | Rat, blanco, Rat |
| Shared Triumph | Alice | Rat |
| Wild Evocation | Bob | Ninguno |
| Recycle | Bob | Ninguno |
| Privileged Position | Bob | Ninguno |
| Vigor | Alice | Ninguno |
| Vigor | Bob | Ninguno |
| Mesmeric Orb | Alice | Ninguno |
| Ancient Tomb | Alice | Ninguno |
| Prismatic Omen | Alice | Ninguno |
| Choke | Alice | Ninguno |
| Blazing Archon | Alice | Ninguno |
| Blazing Archon | Bob | Ninguno |

**Tabla 2.** Texto de los Rotlung Reanimators y Xathrid Necromancers que codifican la máquina universal de Turing (2, 18).

| Programa de Rogozhin | Símbolo leído | Símbolo escrito | Dirección y estado | Texto de la carta |
|---|---|---|---|---|
| $q_1$ | $1$ | $c_2$ | $Lq_1$ | Siempre que un Aetherborn muera, crea un Sliver blanco 2/2. |
| $q_1$ | $\vec{1}$ | $\overleftarrow{1}_1$ | $Rq_1$ | Siempre que un Basilisk muera, crea un Elf verde 2/2. |
| $q_1$ | $\overleftarrow{1}$ | $c_2$ | $Lq_1$ | Siempre que un Cephalid muera, crea un Sliver blanco 2/2. |
| $q_1$ | $\vec{1}_1$ | $1$ | $Rq_1$ | Siempre que un Demon muera, crea un Aetherborn verde 2/2. |
| $q_1$ | $\overleftarrow{1}_1$ | $\vec{1}_1$ | $Lq_1$ | Siempre que un Elf muera, crea un Demon blanco 2/2. |
| $q_1$ | $b$ | $\overleftarrow{b}$ | $Rq_1$ | Siempre que un Faerie muera, crea un Harpy verde 2/2. |
| $q_1$ | $\vec{b}$ | $\overleftarrow{b}_1$ | $Rq_1$ | Siempre que un Giant muera, crea un Juggernaut verde 2/2. |
| $q_1$ | $\overleftarrow{b}$ | $b$ | $Lq_1$ | Siempre que un Harpy muera, crea un Faerie blanco 2/2. |
| $q_1$ | $\vec{b}_1$ | $b$ | $Rq_1$ | Siempre que un Illusion muera, crea un Faerie verde 2/2. |
| $q_1$ | $\overleftarrow{b}_1$ | $\vec{b}_1$ | $Lq_1$ | Siempre que un Juggernaut muera, crea un Illusion blanco 2/2. |
| $q_1$ | $b_2$ | $b_3$ | $Lq_2$ | Siempre que un Kavu muera, crea un Leviathan blanco 2/2 girado. |
| $q_1$ | $b_3$ | $\vec{b}_1$ | $Lq_2$ | Siempre que un Leviathan muera, crea un Illusion blanco 2/2 girado. |
| $q_1$ | $c$ | $\vec{1}$ | $Lq_2$ | Siempre que un Myr muera, crea un Basilisk blanco 2/2 girado. |
| $q_1$ | $\vec{c}$ | $\overleftarrow{c}$ | $Rq_1$ | Siempre que un Noggle muera, crea un Orc verde 2/2. |
| $q_1$ | $\overleftarrow{c}$ | $\vec{c}_1$ | $Lq_1$ | Siempre que un Orc muera, crea un Pegasus blanco 2/2. |
| $q_1$ | $\vec{c}_1$ | $\overleftarrow{c}_1$ | $Rq_2$ | Siempre que un Pegasus muera, crea un Rhino verde 2/2 girado. |
| $q_1$ | $\overleftarrow{c}_1$ | HALT | | Siempre que un Rhino muera, crea un Assassin azul 2/2. |
| $q_1$ | $c_2$ | $\overleftarrow{1}$ | $Rq_1$ | Siempre que un Sliver muera, crea un Cephalid verde 2/2. |
| $q_2$ | $1$ | $\overleftarrow{1}$ | $Rq_2$ | Siempre que un Aetherborn muera, crea un Cephalid verde 2/2. |
| $q_2$ | $\vec{1}$ | $\overleftarrow{1}$ | $Rq_2$ | Siempre que un Basilisk muera, crea un Cephalid verde 2/2. |
| $q_2$ | $\overleftarrow{1}$ | $\vec{1}$ | $Lq_2$ | Siempre que un Cephalid muera, crea un Basilisk blanco 2/2. |
| $q_2$ | $\vec{1}_1$ | $\overleftarrow{1}_1$ | $Rq_2$ | Siempre que un Demon muera, crea un Elf verde 2/2. |
| $q_2$ | $\overleftarrow{1}_1$ | $1$ | $Lq_2$ | Siempre que un Elf muera, crea un Aetherborn blanco 2/2. |
| $q_2$ | $b$ | $b_2$ | $Rq_1$ | Siempre que un Faerie muera, crea un Kavu verde 2/2 girado. |
| $q_2$ | $\vec{b}$ | $\overleftarrow{b}$ | $Rq_2$ | Siempre que un Giant muera, crea un Harpy verde 2/2. |
| $q_2$ | $\overleftarrow{b}$ | $\vec{b}$ | $Lq_2$ | Siempre que un Harpy muera, crea un Giant blanco 2/2. |
| $q_2$ | $\vec{b}_1$ | $\overleftarrow{b}_1$ | $Rq_2$ | Siempre que un Illusion muera, crea un Juggernaut verde 2/2. |
| $q_2$ | $\overleftarrow{b}_1$ | $\vec{b}$ | $Lq_2$ | Siempre que un Juggernaut muera, crea un Giant blanco 2/2. |
| $q_2$ | $b_2$ | $b$ | $Rq_1$ | Siempre que un Kavu muera, crea un Faerie verde 2/2 girado. |
| $q_2$ | $b_3$ | $\overleftarrow{b}_1$ | $Rq_2$ | Siempre que un Leviathan muera, crea un Juggernaut verde 2/2. |
| $q_2$ | $c$ | $\overleftarrow{c}$ | $Rq_2$ | Siempre que un Myr muera, crea un Orc verde 2/2. |
| $q_2$ | $\vec{c}$ | $\overleftarrow{c}$ | $Rq_2$ | Siempre que un Noggle muera, crea un Orc verde 2/2. |
| $q_2$ | $\overleftarrow{c}$ | $\vec{c}$ | $Lq_2$ | Siempre que un Orc muera, crea un Noggle blanco 2/2. |
| $q_2$ | $\vec{c}_1$ | $c_2$ | $Rq_2$ | Siempre que un Pegasus muera, crea un Sliver verde 2/2. |
| $q_2$ | $\overleftarrow{c}_1$ | $c_2$ | $Lq_1$ | Siempre que un Rhino muera, crea un Sliver blanco 2/2 girado. |
| $q_2$ | $c_2$ | $c$ | $Lq_2$ | Siempre que un Sliver muera, crea un Myr blanco 2/2. |

**Tabla 3.** Lista de 60 cartas del mazo para jugar la máquina de Turing en un torneo Legacy.

| Carta | Finalidad | Carta | Finalidad |
|---|---|---|---|
| 4 Ancient Tomb | Arranque | 1 Rotlung Reanimator | Procesamiento lógico |
| 4 Lotus Petal | Arranque | 1 Cloak of Invisibility | Procesamiento lógico |
| 4 Grim Monolith | Dispositivo de maná infinito | 1 Infest | Procesamiento lógico |
| 4 Power Artifact | Dispositivo de maná infinito | 1 Cleansing Beam | Procesamiento lógico |
| 4 Gemstone Array | Dispositivo de maná infinito | 1 Soul Snuffers | Procesamiento lógico |
| 4 Staff of Domination | Robar el resto del mazo | 1 Illusory Gains | Procesamiento lógico |
| 1 Memnarch | Crear copias en fichas | 1 Privileged Position | Procesamiento lógico |
| 1 Stolen Identity | Crear copias en fichas | 1 Steely Resolve | Procesamiento lógico |
| 1 Artificial Evolution | Modificar cartas | 1 Vigor | Procesamiento lógico |
| 1 Olivia Voldaren | Modificar cartas | 1 Fungus Sliver | Procesamiento lógico |
| 1 Glamerdye | Modificar cartas | 1 Dread of Night | Procesamiento lógico |
| 1 Prismatic Lace | Modificar cartas | 1 Wild Evocation | Dispositivo de jugadas forzosas |
| 1 Donate | Modificar el control de cartas | 1 Wheel of Sun and Moon | Dispositivo de jugadas forzosas |
| 1 Reality Ripple | Modificar la fase de las cartas | 1 Shared Triumph | Dispositivo de cinta infinita |
| 1 Djinn Illuminatus | Simplificar la preparación | 1 Xathrid Necromancer | Cambiar de estado |
| 1 Reito Lantern | Simplificar la preparación | 1 Mesmeric Orb | Cambiar de estado |
| 1 Claws of Gix | Simplificar la preparación | 1 Coalition Victory | Dispositivo de parada |
| 1 Riptide Replicator | Preparar la cinta | 1 Prismatic Omen | Dispositivo de parada |
| 1 Capsize | Preparar la cinta | 1 Choke | Dispositivo de parada |
| 1 Karn Liberated | Limpiar tras la preparación | 1 Recycle | Eliminar elecciones |
| 1 Fathom Feeder | Limpiar tras la preparación | 1 Blazing Archon | Eliminar elecciones |
