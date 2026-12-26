# Estado da implementação

Esta entrega é uma fundação de monitoramento, não uma implementação completa da especificação. A leitura opcional de sensores via WMI requer LibreHardwareMonitor com provedor ativo e não foi validada fisicamente neste equipamento. Há seleção de planos de energia do Windows e benchmarks limitados de CPU inteira, cópia de memória e arquivo temporário. Os demais controles, benchmarks e testes de estabilidade exigem integrações e testes em equipamentos compatíveis. Há um instalador NSIS de desenvolvimento, não assinado, testado em instalação e desinstalação por usuário. Não há serviço para operações administrativas. A arquitetura atual separa coleta concorrente da apresentação; há persistência local básica em SQLite; ainda não há serviço privilegiado ou camada multiplataforma completa. A cobertura automatizada inclui cálculo de taxas, isolamento de snapshots, retenção e reabertura do banco, exportações e consulta WMI no equipamento de desenvolvimento.
- A fonte NSIS em `build/installer/ControlMark.nsi` prepara instalação por usuário, atalhos opcionais e desinstalação sem remover o histórico local. É necessário compilar o executável de produção e executar `makensis build/installer/ControlMark.nsi` com NSIS instalado. O instalador foi compilado com NSIS 3.13 e testado em instalação, abertura e desinstalação em pasta temporária; o histórico foi preservado. Não houve validação em instalação limpa de Windows 10/11 nem assinatura.

Alertas térmicos genéricos foram adicionados, mas a fonte WMI não estava disponível para validação física. Eles não fazem interrupção automática de cargas, não conhecem os limites do fabricante e não autorizam testes de estabilidade.

O pacote `internal/thermal` contém um validador testado que rejeita leituras ausentes, repetidas, antigas, inválidas e acima do limite. Ele ainda não está conectado a uma carga ou a uma fonte de sensores com prazo garantido; não habilita testes de estabilidade. O controle de plano de energia registra o plano anterior em arquivo local antes de alterar e permite restauração manual após reiniciar; não há restauração automática após falhas.

O protótipo `internal/thermal/runner.go` implementa pré-verificação, monitoramento e cancelamento cooperativo de cargas. Foi testado com fontes e cargas de teste para sensor indisponível, limite térmico, prazo de leitura e cancelamento. Não há adaptador real que garanta prazo e horário de aquisição, nem capacidade de interromper forçadamente uma carga não cooperativa; o executor não está conectado à interface e não autoriza testes reais de estabilidade.

A página GPU consulta telemetria NVIDIA via ferramenta oficial do driver, em modo somente leitura e com prazo de dois segundos. Nesta máquina foi detectada uma GTX 1650. Essa consulta não constitui benchmark de GPU nem controle direto, e não valida a proteção de testes prolongados.

A telemetria NVIDIA agora também alimenta alertas térmicos genéricos independentes por GPU. Ausência da leitura reinicia a sequência pendente e não limpa um alerta ativo. Estes alertas não interrompem cargas e não substituem limites do fabricante.

A consulta NVIDIA mostra limites de potência reportados pelo driver, incluindo faixa quando disponível. Isso não verifica permissão de escrita nem implementa controle de potência.

O protótipo térmico também limita a duração da consulta seguinte ao vencimento da amostra anterior; um watchdog cancela a carga cooperativa se a amostra expirar. O teste usa fontes simuladas e não valida latência ou cancelamento em hardware real.

Foi implementada uma carga computacional Direct3D 11 limitada, verificada na GTX 1650 deste equipamento. A taxa inclui sincronização e leitura para CPU; não mede renderização 3D, FPS ou estabilidade. Ela usa o binding experimental BSD-3-Clause go-mswin/d3d11, que exige validação em mais drivers e equipamentos. A carga ainda não está integrada ao protótipo térmico.

O benchmark computacional Direct3D 11 agora executa cinco amostras com valores distintos e verifica todos os resultados; apresenta mediana e faixa. O relógio de alta resolução do Windows é usado para a medição. Três execuções completas passaram na GTX 1650 deste equipamento. Ainda não mede estabilidade, proteção térmica ou desempenho gráfico 3D.

A recuperação persistente do plano de energia foi testada com controlador simulado, incluindo falha de alteração e registro corrompido; não foram alterados planos reais durante os testes. Uma falha que destrua o arquivo de recuperação ou remova o plano original não pode ser recuperada automaticamente.

Há um protótipo interno de estabilidade de CPU: um subprocesso separado limita a duração a 30 segundos e no máximo duas threads com ciclo de trabalho reduzido. O guardião térmico cancela e aguarda o subprocesso em caso de limite excedido ou falha da leitura. Testes usam sensores simulados; não há integração de sensor físico com identidade e atualização comprovadas, e a função não está exposta nem empacotada na interface. Não há testes de estabilidade de GPU/RAM nem controle direto de hardware.

O protótipo de subprocesso também inclui carga limitada de RAM (16 MiB), com verificação de dados e exigência de ao menos uma passagem completa. Testes cobrem encerramento ao perder o sensor, usando fonte simulada. A carga não está na interface nem ligada a sensor térmico físico validado; não é uma verificação exaustiva da RAM.

O protótipo de estabilidade também inclui uma carga GPU em subprocesso limitado a cinco segundos, com conferência do nome e fabricante do adaptador antes da execução. Um teste curto executou na GTX 1650 consultando a temperatura NVIDIA real; o desligamento por sobretemperatura foi testado com leituras simuladas. O utilitário não fornece o horário interno de aquisição do sensor, e nome/fabricante não identificam placas idênticas de forma inequívoca. Por isso esta integração não está exposta como proteção térmica pronta nem garante interrupção instantânea de trabalho já submetido à GPU. Controles diretos de hardware continuam indisponíveis.

O protótipo de carga GPU agora exige exatamente um adaptador físico Direct3D e uma GPU NVIDIA, compara nome e fabricante e confere o UUID NVIDIA em cada criação do dispositivo, recusando sistemas ambíguos. Isso reduz a ambiguidade, mas não implementa suporte a várias GPUs nem fornece timestamp físico do sensor. A leitura real e o teste de falha simulada foram exercitados na GTX 1650; o recurso continua desabilitado na interface.

O executor térmico foi corrigido para não registrar sucesso quando uma carga retorna após cancelamento; o caso foi exercitado em 50 repetições com fonte simulada. Não há alteração na disponibilidade de controles ou testes de estabilidade na interface.

A observação NVIDIA agora registra início e fim da consulta e rejeita valores inválidos ou adaptadores ambíguos. Ela foi lida em hardware real; os horários são da consulta, não uma garantia de quando o sensor físico foi atualizado pelo driver. O adaptador é usado apenas no teste interno, não como garantia de proteção em produção.

No protótipo Windows, o subprocesso de estabilidade é associado a um Job Object com encerramento ao fechar o job. Testes verificaram fechamento do job e término do processo proprietário. Existe uma janela entre criação do processo e associação ao job, e trabalho já submetido à GPU pode continuar no driver; por isso o mecanismo ainda não constitui proteção de produção. A consulta térmica NVIDIA não fornece timestamp físico e controles diretos continuam indisponíveis.

Atualização: no Windows, o subprocesso agora é criado suspenso, associado ao Job Object e só então retomado. Falhas de associação cancelam o processo; o retorno de falha de interrupção é preservado. Ainda pode restar um processo suspenso caso o proprietário morra antes da associação; cargas já submetidas à GPU continuam sujeitas ao comportamento do driver. Testes de processo e leitura térmica foram repetidos, mas não substituem validação em mais equipamentos.

Atualização adicional: o subprocesso Windows é criado com PROC_THREAD_ATTRIBUTE_JOB_LIST e CREATE_SUSPENDED. A associação ao job é verificada antes da retomada; não há fallback que rode sem job. Foram testados fechamento do job, término do proprietário e carga curta em GPU real. A documentação pública não garante todos os resultados se o processo criador morrer dentro da própria chamada de criação; e não garante a interrupção instantânea de comandos já enviados ao driver. O recurso continua interno.

O controlador Windows agora consulta o número de processos ativos do job ao concluir ou cancelar a carga. Se um descendente permanecer após o processo principal, o job é encerrado e o esvaziamento é verificado; teste com descendente real passou. Isso não confirma a conclusão de trabalho já submetido ao driver GPU nem resolve limitações de timestamp do sensor.

A tela de estabilidade agora apresenta uma consulta térmica NVIDIA de leitura apenas e explica por que as cargas continuam bloqueadas. Não é um teste de estabilidade nem uma garantia de proteção.

Foi adicionada uma validação interna que rejeita faixas NVIDIA inconsistentes e solicitações de aumento ou fora da faixa reportada. A validação não realiza nem habilita escrita; serviço privilegiado, autenticação, registro de recuperação e testes reais de controle continuam pendentes.

Diagnóstico inclui sinais heurísticos de atividade sustentada para CPU total, RAM, GPUs NVIDIA e contador de atividade do disco físico associado a C:. São sinais de possível limitação, não confirmação causal; há lacunas para latência, FPS, núcleos individuais e outros discos. Temperaturas dependem de NVIDIA ou LibreHardwareMonitor.

Foi implementada uma transação interna experimental para redução de potência de GPU, com registro exclusivo anterior à alteração, confirmação por releitura e restauração manual. Ela só foi testada com driver simulado; não há implementação de escrita real nem serviço privilegiado autenticado. O registro não garante recuperação se o arquivo ou o dispositivo forem perdidos.

Há agora uma camada interna para limites NVIDIA que valida UUID, consulta faixa do driver e prepara a operação oficial por nvidia-smi; ela é privada ao pacote e não está ligada à interface nem a um servidor IPC. Os testes simularam a escrita e verificaram que o registro precede o comando; a consulta de limites foi testada somente em leitura na GTX 1650. Ainda não existe serviço Windows autenticado, controle real liberado, recuperação protegida por ACL validada ou validação física de escrita.
