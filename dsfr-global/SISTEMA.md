# DSFR Global — o que o sistema faz

Plataforma que prepara profissionais de tecnologia para conquistar vagas internacionais. A premissa não é ensinar inglês: é treinar a pessoa a **trabalhar em inglês** — falar de arquitetura, defender decisões técnicas e passar por uma entrevista real sem travar.

A régua do produto é empregabilidade. Nunca "seu inglês é B2", sempre "nesta resposta você cobriu 3 dos 5 pontos que a vaga espera".

---

## O problema

Milhares de desenvolvedores têm capacidade técnica para trabalhar remotamente para empresas de fora, mas não se candidatam porque acham que o inglês não é suficiente. Cursos ensinam gramática. Aplicativos ensinam vocabulário. Nenhum treina a situação real: responder a um tech lead, em inglês, sobre uma stack específica, sob pressão.

---

## Como funciona na prática

O fluxo completo do usuário:

1. **Cadastra o currículo** (`My Résumé`) — cola o texto do CV.
2. **Cadastra as vagas-alvo** (`Target Job`) — quantas quiser, em cards: título, empresa, senioridade, stack e a descrição completa. Uma fica marcada como ativa.
3. **Conecta a própria chave de IA** (`AI Settings`) — OpenAI, Anthropic ou Google Gemini.
4. **Gera a entrevista** (`Interviews`) — a IA lê o currículo e a vaga e monta um roteiro de 8 perguntas (RH + técnicas da stack), com resposta-modelo para cada uma, no nível de inglês escolhido.
5. **Treina falando** — a entrevistadora **fala a pergunta em voz alta** e um **teleprompter** mostra em letras grandes o que responder. O usuário grava a própria resposta pelo microfone.
6. **Recebe o relatório no fim** — nota geral da sessão e, pergunta a pergunta: o que falou, o que cobriu, o que faltou e dicas específicas.
7. **Prepara a entrevista real** (`Prep Pack`) — dossiê por vaga: pitch de abertura, 10 perguntas prováveis com respostas ancoradas no currículo, perguntas para fazer ao entrevistador, e os pontos fracos do perfil com como contorná-los.
8. **Faz o debrief depois** (`Debrief`) — conta (por voz ou texto, em português ou inglês) como foi a entrevista real; a IA devolve nota, o que foi bem, o que melhorar, versões melhores das respostas e um rascunho de e-mail de agradecimento.

---

## Telas

| Tela | O que faz | Status |
|---|---|---|
| **Dashboard** | DSFR Score, contadores (entrevistas treinadas, respostas pontuadas, entrevistas reais), calendário de treinos e lista de vagas | Implementado |
| **My Résumé** | Cadastro do currículo em texto | Implementado |
| **Target Job** | CRUD de vagas em cards, vaga ativa, atalho para treinar | Implementado |
| **Source Job** | Busca de vagas por país (JSearch/Google for Jobs com chave do usuário, ou Himalayas grátis), ordenadas pela compatibilidade com o currículo, com botão para adicionar às vagas-alvo | Implementado |
| **Resume Match** | Nota 0–10 do currículo contra uma vaga e versão adaptada usando só experiência real confirmada | Implementado |
| **Interviews** | Geração do roteiro, teleprompter, voz da entrevistadora, gravação, relatório final | Implementado |
| **Daily Practice** | Refaz em inglês as dailies reais do dia (até 6, nomes editáveis): rascunho em português, versão em inglês pela IA, treino falado com 3 níveis de apoio, pergunta surpresa do tech lead e histórico por data | Implementado |
| **Resume Talk** | Currículo falado: pitch de 60–90s (base e um por vaga-alvo), cada experiência, histórias STAR e perguntas clássicas, com o mesmo treino falado | Implementado |
| **Níveis de flow** | O nível (1–4) de cada módulo falado, o que falta para subir, voltar um nível e o histórico de flow de cada módulo | Implementado |
| **Progress Reports** | Contador de entrevistas e relatório a cada 10: evolução, erros repetidos, pontos esquecidos e correções das piores respostas | Implementado |
| **Prep Pack** | Dossiê de preparação por vaga | Implementado |
| **Debrief** | Análise de entrevista real, com ditado por voz | Implementado |
| **AI Settings** | Cadastro da chave de IA do usuário (BYOK) | Implementado |
| **My Journey** | Trilha calculada dos dados reais (sem IA): 7 etapas, próximas missões por impacto, streak, tópicos dominados x em evolução | Implementado |
| **GAP Analysis** | Compatibilidade geral, técnica (IA) e linguística (medida na prática), requisitos, tecnologias faltando, vocabulário, soft skills e plano de ação | Implementado |
| **Coach** | Chat com mentor de IA que conhece os dados do usuário e guarda o histórico | Implementado |

---

## O motor de avaliação (sem IA)

A parte mais importante da arquitetura: **a avaliação das respostas não usa IA**.

A primeira versão chamava o modelo a cada resposta. Isso custava uma requisição por pergunta — oito por sessão, ~7 segundos de espera cada, e estourava o limite gratuito dos provedores (o Gemini corta em 20 requisições por minuto). O motor atual roda em Go, no próprio servidor, em microssegundos, sem token nenhum.

Ele compara o que foi falado com a resposta-modelo do teleprompter e mede quatro dimensões:

- **Conteúdo** — quantos dos pontos esperados da pergunta foram realmente ditos. É a nota que mais pesa, porque é o que o entrevistador de fato julga.
- **Vocabulário** — quanto do vocabulário técnico da resposta foi reaproveitado.
- **Fluência** — tamanho da resposta contra o alvo, densidade de vícios de linguagem (*um*, *like*, *basically*) e repetição de palavras.
- **Gramática** — lista curada de erros frequentes de quem fala português: `I is`, `people is`, `informations`, `explain me`, `depend of`, `more better`.

Nota final: `(conteúdo×4 + vocabulário×2 + fluência×2 + gramática×2) / 10`.

**Tolerância a erro de transcrição.** O reconhecimento de voz do navegador é treinado em linguagem cotidiana e destrói termos técnicos — "GraphQL" vira "black girl", "Kubernetes" vira "communities". O motor usa distância de edição e comparação de prefixo para aceitar essas variações, então o usuário não perde ponto por erro do motor de voz. Além disso, o front pede três alternativas de transcrição e escolhe a que mais compartilha vocabulário com a resposta esperada, e a transcrição fica editável antes de pontuar.

**Limite honesto:** gramática offline detecta erros conhecidos, não faz crítica aberta de texto. Isso é uma troca deliberada por velocidade instantânea, custo zero e nenhum estouro de cota.

---

## Resume Match (adaptar o currículo à vaga)

Inspirado no fluxo do JobStep: pontuar, comparar com a vaga, adaptar.

1. **Entrada** — a vaga por texto, print/PDF ou uma vaga salva; o currículo salvo, colado ou enviado (PDF, DOCX, TXT). DOCX é lido localmente em Go, sem IA; print e PDF são transcritos pelo provedor do usuário.
2. **Análise** — nota de 0 a 10, breakdown (hard skills, experiência, keywords, impacto), cada requisito como *met / partial / missing* com o trecho do currículo que o comprova, e as keywords ausentes.
3. **Nota ≥ 8** — currículo já forte para a vaga; não precisa reescrever.
4. **Nota < 8** — o usuário marca o que **realmente já usou** e diz onde. A reescrita reordena, troca a terminologia pela da vaga, escreve um resumo direcionado e insere as habilidades confirmadas no cargo certo.
5. **Re-score independente** — a versão nova é avaliada por uma chamada separada, com a mesma rubrica, para a nota "depois" não ser a IA corrigindo a própria prova.

Regra central do prompt: nunca inventar empregador, cargo, data, certificação, número ou conquista, nem inflar escopo ("trabalhei em" não vira "liderei"). O que não está no currículo e não foi confirmado fica de fora. Se mesmo assim a nota não chega a 8, a tela diz com honestidade o que falta estudar. Testado contra o Gemini: com Kafka e AWS confirmados, a IA incluiu os dois no cargo certo e não adicionou Kubernetes, Terraform, GraphQL nem Datadog.

Exporta em texto, cópia ou PDF (layout limpo, compatível com ATS, pelo "Salvar como PDF" do navegador). Histórico fica em `resume_tailorings`.

## Idioma do site (PT / EN)

O site abre em português; o seletor PT | EN fica no topo e a escolha fica salva no navegador. **A tela de Interviews fica sempre em inglês** — é o treino.

- **Interface**: escrita em inglês e traduzida na página por um dicionário (`core/i18n/pt.ts`, texto em inglês → português) e alguns padrões para frases com valores. Os templates não mudaram; um texto que faltar no dicionário só aparece em inglês. Áreas com `data-i18n-skip` nunca são traduzidas: a tela de Interviews e todo conteúdo escrito pelo usuário ou pela IA (transcrições, respostas, currículo, vagas).
- **IA**: o site manda o idioma em cada pedido (`X-App-Lang`). Em português, a IA escreve explicações, avaliações, dicas, "por quê", metas e planos em português, e mantém em inglês tudo que o candidato vai falar ou enviar — respostas-modelo e corrigidas, pitch, perguntas, frases de exemplo, termos de vocabulário, currículo, e-mail. Vale para GAP, relatórios de progresso, Prep Pack, Debrief e Resume Match. O Coach responde no idioma em que a pessoa escreve.
- **Textos calculados no servidor**: a My Journey e os erros repetidos dos relatórios têm versão em português.

## Source Job

Busca diária de vagas internacionais. **O LinkedIn nunca é raspado** — o contrato de usuário dele proíbe e ele bloqueia servidores; as vagas vêm de APIs públicas:

- **Com chave do JSearch** (RapidAPI, plano grátis ~200 buscas/mês, guardada criptografada): Google for Jobs, que agrega LinkedIn, Indeed, Glassdoor e páginas de carreira — inclui vagas híbridas.
- **Sem chave**: Himalayas (grátis, sem chave), só vagas 100% remotas; a tela avisa e credita a fonte.

Filtros: termos de busca (padrão montado do currículo, ex. "Java or Go backend engineer"), país, data de publicação e "Só 100% remotas" (desligado por padrão, para híbridas aparecerem). Cada vaga mostra a compatibilidade (quanto da stack da vaga o currículo já tem), as tecnologias que você tem e as que faltam, e o modo (remoto/híbrido/presencial). **+ Adicionar** cria a vaga em Vagas-alvo com título, empresa, senioridade, stack e a descrição completa (com link de candidatura); a vaga fica marcada como adicionada e ganha o atalho para treinar. Adicionar de novo não duplica.

O contador de entrevistas (x/10) também aparece no item Interviews do menu.

## Treino falado: Daily Practice e Resume Talk

Os dois módulos usam o mesmo motor. Cada coisa a treinar (uma daily, o pitch, uma experiência, uma história STAR, uma pergunta) é um **item** com roteiro em inglês, pontos-chave, frases-âncora (PT → EN) e perguntas de acompanhamento.

- **Níveis:** os do motor de progressão (abaixo), com o nível do módulo. Nos níveis 3–4 a pergunta surpresa aparece sozinha depois da fala; sem rascunho, a resposta modelo só aparece depois de falar.
- **Gravação:** reconhecimento de voz do navegador (en-US). Silêncio de 2,5s ou mais entre palavras conta como **travada**; o tempo de fala termina na última palavra ouvida. A transcrição pode ser corrigida antes de avaliar; sem microfone, dá para digitar.
- **Nota (sem IA):** fluidez (travadas por minuto, ritmo de 100–165 palavras/min, vícios de linguagem) 45%, cobertura dos pontos-chave 35%, gramática 20%. Na pergunta surpresa não há roteiro: fluidez 75% e gramática 25%. XP = nota/10 × 1 / 1,25 / 1,5 / 2 conforme o nível (metade na pergunta surpresa). Dicas em português: travadas, pitch fora dos 60–90s, ritmo, vícios, pontos esquecidos, erros de gramática.
- **Correção com IA** (opcional, por tentativa): texto corrigido, erros explicados e uma dica.
- **Evolução:** sequência de dias, XP total, nível (Iniciante → Engenheiro fluente), esta semana x semana passada (tentativas, minutos falando, nota, fluidez, travadas por minuto) e gráfico dos últimos 28 dias.

**Daily Practice.** Rascunho dos 3 blocos com cronômetro (meta: menos de 2 min). Uma única chamada de IA escreve as três versões em inglês ("Yesterday I…", "Today I'm going to…", "I'm blocked by…"), usando só fatos das anotações. Mudar a anotação descarta a versão em inglês antiga, mas mantém o progresso. Qualquer dia anterior pode ser reaberto e repetido pelo histórico.

**Resume Talk.** "Gerar a partir do meu currículo" cria, numa chamada, o que falta: pitch base, uma peça por experiência, pelo menos 3 histórias STAR e as 4 perguntas clássicas (por que empresa internacional, por que sair, maior desafio técnico, conflito no time) — sem inventar fatos; detalhes ausentes viram `[colchetes]` para preencher. Nunca sobrescreve itens existentes e não chama a IA se não falta nada. Pitch por vaga-alvo, histórias novas a partir de anotações em português ("Reescrever a partir das anotações") e edição manual do roteiro.

## Motor de progressão (Níveis de flow)

Uma metodologia só para todo módulo falado — **Daily Practice**, **simulação de entrevista** e **Resume Talk (pitch)**: o rascunho é retirado aos poucos (*scaffolding*). Cada módulo tem o próprio nível; o motor de métricas, as regras e a gamificação são os mesmos.

| Nível | O que aparece na tela |
|---|---|
| 1 · 📜 Rascunho completo | A resposta modelo inteira, para ler/falar junto |
| 2 · ✂️ Rascunho parcial | Só o começo de cada oração (2–4 palavras + "…") |
| 3 · ⚓ Âncoras | 3–5 palavras por ideia (dos pontos-chave, ou extraídas do texto) |
| 4 · 🎯 Sem rascunho | Nada — como na situação real |

**Amostras.** Toda resposta falada vira uma amostra de flow (`flow_samples`): módulo, nível em que foi falada, nota, fluidez, tempo falando e travadas. Na entrevista, o navegador mede tempo e pausas de cada resposta (silêncio de 2,5s+ = travada); as respostas de uma mesma entrevista contam como **uma** sessão. Perguntas surpresa são avaliadas, mas não contam para o nível.

**Subida automática.** Medida nas últimas 10 respostas principais dadas no nível atual desde que ele começou:

| Para sair do nível | Sessões | Dias diferentes | Fluidez média | Nota média | Travadas/min | Tempo falando |
|---|---|---|---|---|---|---|
| 1 → 2 | 5 | 2 | ≥ 70 | ≥ 70 | ≤ 2,0 | ≥ 3 min |
| 2 → 3 | 5 | 2 | ≥ 72 | ≥ 70 | ≤ 1,5 | ≥ 3 min |
| 3 → 4 | 6 | 3 | ≥ 75 | ≥ 72 | ≤ 1,0 | ≥ 4 min |

Quando tudo fica verde, o nível sobe sozinho e a tela comemora ("você já não precisa do rascunho completo"). Respostas digitadas (sem tempo medido) contam para sessões e notas, mas não provam fluidez: travadas/min e tempo falando ficam pendentes.

**Voltar sem punição.** Se a fluidez média das 3 últimas respostas no nível cair abaixo de 55, ou 20+ pontos abaixo do que era no nível anterior, o painel sugere voltar um nível. O usuário pode escolher qualquer nível já desbloqueado a qualquer momento; voltar não tira o que foi desbloqueado. Treinar abaixo do nível atual é permitido (aquecimento), mas só as respostas no nível atual contam para subir.

**Entrevista nos níveis altos.** Nos níveis 3–4, depois de cada resposta a entrevistadora improvisa um follow-up sorteado (exemplo concreto, trade-offs, o que faria diferente, impacto, escala…), sem repetir na sessão, falado em voz alta e respondido por voz — para não decorar roteiro.

**Histórico.** A tela Níveis de flow mostra os três módulos lado a lado com o gráfico dos últimos 90 dias (fluidez e nota por dia, pontos coloridos pelo nível). Na primeira subida da API após esta versão, os treinos anteriores entram no histórico (tentativas faladas e respostas de entrevista, estas como nível 1 e sem tempo).

## Source Job: busca que nunca abre vazia

A busca padrão usa as palavras do currículo (ex.: "Java or Go backend engineer"), EUA e último mês. Se a primeira página volta vazia, o servidor amplia em etapas — menos palavras ("Java backend"), qualquer país, último mês, só a linguagem, todas as vagas recentes — até achar vagas, e responde com `applied` (o que foi ampliado). A tela mostra os filtros que realmente trouxeram os resultados, explica a ampliação e oferece "Voltar aos meus filtros" (busca exata, `exact=true`). Sem chave do JSearch, "Só 100% remotas" aparece ligado e travado (a fonte grátis só tem remotas) e vagas cuja descrição pede presença são descartadas.

## Relatório de progresso: notas coerentes

As notas do relatório saem do avaliador local, recalculado a partir das respostas guardadas (`ReportStatsVersion`; relatórios antigos são recalculados ao abrir, mantendo as correções da IA). Pontos da rubrica são comparados pelos termos de conteúdo (sem verbos descritivos como "demonstrates", "explains"), e fluência/gramática têm um teto pela relevância da resposta (40 + 60% da cobertura da resposta modelo), para o relatório nunca mostrar fluência 92 ao lado de conteúdo 7. A barra de cada entrevista é a média das suas respostas recalculadas.

## Respostas da IA em JSON (robustez)

Toda geração que espera JSON (roteiro de entrevista, relatório de progresso, GAP, Prep Pack, Debrief, Resume Match, Daily Practice, Resume Talk, correção de fala) passa por `completeJSON` (`application/practice/aijson.go`):

1. **Leitura tolerante** (`decodeAIJSON`): acha o JSON no meio de texto ou markdown, aceita objeto embrulhado em lista e conserta vírgula sobrando, aspas tipográficas, quebra de linha dentro de texto e resposta cortada pelo limite de tokens (fecha o que ficou aberto e mantém o que chegou).
2. **Autocorreção**: se ainda não der, devolve a resposta à IA pedindo o mesmo conteúdo em JSON válido; depois tenta uma geração nova. Falha de rede é repetida uma vez, sem gastar essas tentativas.
3. **Mensagem amigável**: só depois de três respostas inutilizáveis o usuário vê um aviso (no idioma do site) sugerindo tentar de novo ou trocar o modelo — nunca o erro técnico do parser.

## Nota de Fala (Painel)

A **Fala** vem das respostas faladas e cronometradas de qualquer módulo (as últimas 40 amostras do motor de progressão), não mais da fluidez estimada pelo texto — que dava ~99 para quem lia o teleprompter. Cada resposta vale 60% fluidez (travadas, ritmo, vícios) e 40% qualidade (a nota da resposta).

- **Lida com rascunho** (níveis 1–2) e **Espontânea** (níveis 3–4) aparecem separadas, como medidas.
- A nota geral credita a fala lida só em parte (rascunho completo 60%, parcial 75%) e dá peso dobrado à espontânea, então fica entre as duas e perto do que importa numa entrevista real.
- Respostas digitadas ou sem tempo medido e perguntas surpresa não entram. Antes de qualquer resposta cronometrada, a nota é uma estimativa pelo texto (com o desconto de fala lida) e o Painel avisa.

## Idioma das telas

O site segue o idioma escolhido (PT/EN), inclusive datas, dias da semana e o título da aba. Ficam em inglês de propósito: a tela de **Entrevistas** (é o treino — um aviso em português explica isso no topo), o conteúdo de treino em inglês dos outros módulos e os nomes dos módulos (Source Job, Resume Match, Daily Practice, Resume Talk, Prep Pack, Debrief, GAP Analysis). Análises que a IA escreveu em inglês antes da troca de idioma (GAP, Debrief) mostram um aviso; no GAP, "Reanalisar em português" gera de novo no idioma atual.

## Progress Reports (a cada 10 entrevistas)

Cada entrevista simulada concluída conta, inclusive replays. A tela de entrevistas mostra o contador ("3/10 — 7 interviews to your next progress report"). Na 10ª, 20ª etc., o resultado da sessão já traz o aviso com o link do relatório novo.

O relatório tem duas partes:

- **Calculada (sem IA, pronta na hora)** — média geral e das 4 dimensões com a variação contra as 10 anteriores, nota de cada entrevista, erros que se repetiram (gramática, fluência, tamanho da resposta, com contagem), pontos esperados que mais ficaram de fora, tópicos do ciclo e a melhor resposta.
- **Correções (uma chamada de IA)** — feita ao abrir o relatório pela primeira vez. A IA reescreve as 5 piores respostas (com pelo menos 5 palavras) do jeito que um profissional fluente diria, mantendo o conteúdo real. Também aponta cada erro (errado → certo → por quê), dá 4–5 dicas pessoais e 3 metas para as próximas 10. Erros de transcrição óbvios são ignorados. Pode ser regenerada.

Ciclos já fechados antes da funcionalidade existir ganham relatório na primeira visita. Cada ciclo usa só as respostas do seu intervalo de tempo. Fica em `progress_reports` (único por usuário + ciclo).

## GAP Analysis

Responde "quão longe estou de ser contratado para esta vaga?". São dois lados, de origens diferentes de propósito:

- **Técnico (IA)** — a IA compara o currículo da vaga (o adaptado, se houver) com a descrição: nota 0–100, cada requisito como *strong / partial / missing* com a evidência, tecnologias faltando (must/nice) e como fechar cada uma, 10 termos de vocabulário em inglês para usar na entrevista, soft skills e plano de ação. Fica salvo em `gap_analyses`.
- **Linguístico (medido)** — média de fluência, gramática e vocabulário das respostas faladas de verdade. A IA nunca estima o inglês a partir do currículo. É calculado na leitura, então sobe conforme a pessoa treina, sem refazer a análise.

Nota geral: `técnico×60% + linguístico×40%`. Sem nenhuma resposta pontuada, a geral é só a técnica e a tela avisa que o inglês ainda não foi medido. A tela também mostra os tópicos em que as respostas ficam abaixo de 75%, com atalho para treinar.

## My Journey

Trilha calculada, **sem IA**: instantânea, grátis e sempre atual. Tudo vem dos dados reais (currículo, vagas, notas, tópicos, GAP, Prep Pack, debriefs).

- **7 etapas**: configurar perfil → currículo 8/10 → GAP → praticar (3 sessões, nota 70+) → dominar tópicos (3 com 75%+ e nenhum atrasado) → Prep Pack → debrief. A primeira não concluída fica marcada como "You are here".
- **Até 5 missões**, por impacto: setup pendente (e nada mais até concluir), os 2 tópicos mais fracos, a dimensão de inglês mais fraca abaixo de 70, tecnologias *must* faltando no GAP, currículo abaixo de 8, GAP não feito, tópico novo (se praticou menos de 3), o que o último debrief mandou estudar, Prep Pack.
- **Tópico dominado** (75%+ de conteúdo em 2+ respostas) nunca volta como missão.
- Os botões de treino abrem a tela de entrevistas já com vaga, tópico e foco marcados (`/interviews?job=…&topics=…&focus=…`).
- Streak de dias seguidos treinando, calculado no navegador no fuso do usuário.

## Coach

Chat com mentor de IA. A memória tem duas camadas: o histórico salvo em `coach_messages` (as últimas 20 mensagens entram em cada pedido) e um retrato do perfil refeito a cada mensagem (vaga, currículo, DSFR Score, tópicos, GAP e último debrief). Assim o Coach sabe do progresso feito em qualquer tela, não só no chat.

Responde no idioma em que a pessoa escreve. Quando ela escreve em inglês com erro relevante, termina com uma linha "💬 English tip". Pode fazer mini-entrevista no chat, uma pergunta por vez. Segue as mesmas regras do resto do produto: nunca inventa experiência e recusa ajuda oculta em entrevista ao vivo. A IA é chamada antes de salvar, então uma falha nunca deixa pergunta sem resposta no histórico. O histórico pode ser apagado pela tela.

## Onde a IA é usada

A IA entra só onde precisa de criatividade e conhecimento de mundo:

- Gerar o roteiro da entrevista a partir do currículo + vaga
- Montar o Prep Pack
- Analisar o debrief da entrevista real
- GAP Analysis (parte técnica)
- Conversa com o Coach
- Versão em inglês das dailies, roteiros do Resume Talk e correção de tentativas faladas

**Bring Your Own Key (BYOK).** Cada usuário cadastra a própria chave, e ela é gravada **criptografada com AES-256-GCM**. A API nunca devolve a chave completa — só mascarada (`••••••••abcd`). Provedores suportados: Groq (`openai/gpt-oss-120b`, grátis), Gemini (`gemini-flash-latest`), DeepSeek (`deepseek-flash`, pensamento desligado para ser rápido), OpenAI (`gpt-4o-mini`) e Anthropic (`claude-haiku-4.5`). O botão **Test connection** do AI Settings (e o salvamento, automaticamente) manda uma mensagem mínima pelo mesmo caminho que as outras telas usam e mostra se funcionou, o modelo realmente chamado e o tempo de resposta. Se a chave for recusada, aponta o painel do provedor; se o modelo salvo não for um nome válido (um número de projeto, por exemplo), avisa que o padrão foi usado. Se o usuário não tiver chave, o sistema cai na chave do servidor, se houver; senão devolve 503 com mensagem clara.

### O que o sistema deliberadamente não faz

Não existe — e não será construído — assistente que escute uma entrevista real e dite respostas para o candidato ler. Isso é assistência oculta numa avaliação: a empresa está tentando conhecer o candidato e receberia as respostas de uma IA. O Prep Pack e o Debrief atacam o mesmo medo (travar na hora) pelo caminho legítimo: você estuda antes, e as respostas são suas.

---

## DSFR Score

Nota agregada mostrada no dashboard, calculada no banco a partir das avaliações reais:

- Média das **últimas 20 respostas** pontuadas
- **Entrevistas reais (debriefs) pesam o dobro** das simuladas — desempenho sob pressão real é o sinal mais honesto
- `Overall Readiness` combina as dimensões com peso maior para a nota de entrevista

O calendário mostra, por dia, quantas sessões foram treinadas; ao passar o mouse (ou focar pelo teclado) aparece qual vaga, quantas respostas e a nota.

---

## Arquitetura

### Stack

| Camada | Tecnologia |
|---|---|
| Frontend | Angular 18 standalone, Signals, Tailwind CSS, dark mode |
| Backend | Go 1.22, Gin, Clean Architecture, DDD |
| Banco | PostgreSQL (Neon) |
| Auth | JWT de acesso (15 min) + refresh token opaco de uso único (7 dias), bcrypt |
| Voz | Web Speech API do navegador (síntese e reconhecimento) |
| Infra | Docker, Render (API + site estático) |

Não há Redis: os tokens de refresh e de reset de senha ficam no Postgres. Foi uma decisão forçada pelo limite de uma instância gratuita de Key Value no Render, e acabou simplificando a stack.

### Camadas do backend

```
cmd/api/                    Composition root (injeção de dependências)
internal/
  domain/                   Entidades e contratos, sem dependências externas
    user/  career/
  application/              Casos de uso
    auth/  practice/        (practice/localscore.go = motor de avaliação)
  infrastructure/           Implementações
    persistence/postgres/   repositórios pgx + migrations no boot
    security/               bcrypt, JWT, SecretBox (AES-GCM)
    ai/                     clientes OpenAI, Anthropic, Gemini + factory
  interfaces/http/          handlers, middlewares (auth, CORS, rate limit), router
```

A regra de dependência aponta para dentro: `domain` não conhece Gin, pgx nem provedor de IA.

### Tabelas

| Tabela | Para quê |
|---|---|
| `users` | Conta e perfil |
| `auth_tokens` | Refresh e reset de senha (uso único, com TTL) |
| `resumes` | Currículo do usuário |
| `jobs` | Vagas-alvo (várias por usuário, uma ativa) |
| `interviews` | Roteiros gerados, com turnos em JSONB |
| `answer_evaluations` | Nota de cada resposta falada |
| `practice_sessions` | Sessão concluída — alimenta o calendário |
| `prep_packs` | Dossiês de preparação |
| `debriefs` | Análises de entrevistas reais |
| `ai_settings` | Provedor e chave criptografada do usuário |
| `gap_analyses` | Análises GAP (parte técnica, por vaga) |
| `coach_messages` | Histórico de conversa com o Coach |
| `progress_reports` | Relatório a cada 10 entrevistas (estatísticas + correções da IA) |
| `job_source_settings` | Chave do JSearch do usuário (criptografada) |
| `speech_settings` | Nomes das dailies do usuário |
| `speech_items` | Itens do treino falado (dailies por dia e peças do Resume Talk), com nível e melhor nota |
| `speech_attempts` | Cada tentativa falada com métricas, dicas e correção da IA |
| `flow_samples` | Motor de progressão: cada resposta falada de qualquer módulo (nível, nota, fluidez, tempo, travadas) |
| `module_progress` | Nível atual e nível máximo desbloqueado de cada módulo |

As migrations rodam de forma idempotente na subida da API, porque o Neon não tem hook de inicialização. Rodam dentro de um advisory lock do Postgres, para duas instâncias subindo juntas num deploy não travarem uma à outra.

---

## API

Todas sob `/api/v1`. As rotas protegidas exigem `Authorization: Bearer <token>`.

**Autenticação**
```
POST /auth/register          POST /auth/login
POST /auth/refresh           POST /auth/logout
POST /auth/forgot-password   POST /auth/reset-password
GET  /me
```

**Currículo e vagas**
```
GET|PUT /resume
GET|POST /jobs      PUT|DELETE /jobs/:id      POST /jobs/:id/activate
```

**Entrevista e pontuação**
```
GET  /interview/topics
POST /interview/generate          GET  /interview/latest
POST /interview/score-session     POST /interview/evaluate
GET  /sessions
GET  /scores                      GET  /scores/topics
```

**Preparação e debrief**
```
POST /prep/generate      GET /prep/:jobId
POST|GET /debrief
GET|PUT /ai-settings      POST /ai-settings/test
```

**GAP, Journey e Coach**
```
POST /gap/generate       GET /gap/:jobId
GET  /journey
GET  /progress           GET /progress/reports/:id      POST /progress/reports/:id/corrections
GET  /job-source/search   POST /job-source/import        GET|PUT|DELETE /job-source/settings
GET|POST|DELETE /coach/messages
```

**Daily Practice, Resume Talk e treino falado**
```
GET|PUT /daily/teams      GET /daily/history
GET /daily/days/:day      PUT /daily/days/:day/notes      POST /daily/days/:day/prepare[?force=true]
GET /resume-talk          POST /resume-talk/generate      POST /resume-talk/pitch      POST /resume-talk/items
PUT|DELETE /speaking/items/:id        POST /speaking/items/:id/rewrite
GET|POST /speaking/items/:id/attempts POST /speaking/attempts/:id/correct
GET /speaking/stats?module=daily|resume&tz=&days=
```

**Motor de progressão** (`:module` = `daily`, `interview` ou `resume`)
```
GET /progression                     GET /progression/:module
PUT /progression/:module/level       GET /progression/:module/history?tz=&days=
```
`POST /interview/score-session` aceita `level`, o tempo/pausas de cada resposta e `follow_ups`; a resposta traz `flow`, `follow_ups` e `progression`.

`GET /healthz` responde fora do prefixo, para o health check do Render.

---

## Rodando local

```bash
# Banco
docker compose -f docker/docker-compose.yml up -d postgres

# API  →  http://localhost:8080/healthz
cd backend && go run ./cmd/api

# Front →  http://localhost:4200
cd frontend && npm install && npm start
```

Variáveis da API (ver `backend/.env.example`): `DATABASE_URL`, `JWT_SECRET`, `ALLOWED_ORIGINS` e, opcionalmente, `ANTHROPIC_API_KEY` / `OPENAI_API_KEY` como fallback do servidor.

## Deploy

`render.yaml` na raiz do repositório descreve os dois serviços (API em Docker e site estático). O Postgres é externo, no Neon — basta colar a connection string *pooled* em `DATABASE_URL`. Detalhes em `DEPLOY.md`.

No plano gratuito a API hiberna após inatividade: a primeira requisição depois de um tempo parado leva de 30 a 60 segundos.

---

## Requisitos de navegador

Gravação de voz usa a Web Speech API, disponível em **Chrome e Edge**. Em outros navegadores a tela avisa e o treino continua funcionando como leitura em voz alta, sem pontuação automática.

---

## Regra que guia o produto

Toda funcionalidade precisa responder sim a uma pergunta:

> Isso aumenta a chance do usuário conquistar uma vaga internacional?

Se a resposta for não, não entra.
