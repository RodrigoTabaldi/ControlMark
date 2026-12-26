# ControlMark

Protótipo desktop Windows de monitoramento local, construído com Go, Wails, React, TypeScript, Zustand e uPlot. Esta versão é uma base inicial, não uma distribuição pública completa.

## Funcionalidades implementadas

- Utilização total e identificação da CPU, contagens de núcleos e processadores lógicos.
- Memória física, capacidade e ocupação da unidade C:, taxas agregadas de disco e rede.
- Histórico temporário da CPU no gráfico e até 50 processos ordenados por memória residente.
- Histórico local SQLite de CPU, memória e ocupação de C:, amostrado a cada 10 segundos com retenção de sete dias; exportação CSV e JSON.
- Inventário WMI de adaptadores gráficos, placa-mãe, BIOS e baterias informadas pelo Windows.
- Telemetria NVIDIA somente leitura via `nvidia-smi` do driver: temperatura, utilização, clock, memória e potência quando disponíveis; sem suporte equivalente para AMD/Intel.
- Leitura opcional dos sensores disponibilizados pelo provedor WMI do LibreHardwareMonitor; o auxiliar precisa estar instalado e disponibilizar esse provedor.
- Consulta e ativação manual de planos de energia existentes do Windows, mediante confirmação, com registro local do plano anterior para restauração manual após reiniciar. A recuperação depende de o registro e o plano original continuarem disponíveis.
- Alertas de CPU e RAM configuráveis para a sessão e alertas térmicos genéricos (85 °C, normalização em 80 °C), com três amostras e histerese; os eventos permanecem em memória. Os térmicos dependem do provedor LibreHardwareMonitor ou da telemetria NVIDIA via driver, não substituem proteções nem limites do fabricante e não foram validados com sensores reais neste equipamento.
- Benchmark computacional Direct3D 11 curto e verificado em cinco execuções, com mediana e faixa de tempo de envio, sincronização e leitura; não mede FPS nem estabilidade.
- Benchmarks breves de CPU (aritmética inteira sequencial, uma thread) e RAM (cópia sequencial cacheável), ambos de tamanho limitado; não são testes de estabilidade.
- Benchmark sequencial da unidade temporária com arquivo de 16 MiB, sincronização, verificação dos dados e remoção do arquivo. A leitura pode ser atendida pelo cache; não equivale a um teste de I/O direto nem mede a velocidade máxima do dispositivo.
- Interface com navegação e indicação explícita dos recursos indisponíveis. Nenhuma métrica é simulada.

As taxas de I/O são diferenças entre contadores acumulados, divididas pelo tempo decorrido. Na primeira amostra, em reinicializações dos contadores ou em caso de erro, são indisponíveis. Disco e rede incluem os dispositivos/interfaces reportados pelo sistema; espaço em disco refere-se somente à unidade C:. As medidas dependem das permissões e disponibilidade da API. O gráfico mantém até 60 amostras em memória e é descartado ao fechar a aplicação. O banco SQLite fica em `%APPDATA%\ControlMark\history.db`; o histórico é armazenado localmente e retido por sete dias. A visualização lista as últimas 24 horas; a exportação inclui até sete dias e não sobrescreve arquivos existentes.

## Compilação

Requisitos: Windows 10/11 x64, Go, Node.js, runtime WebView2 e ambiente Wails v2 com compilador C conforme a documentação oficial do Wails.

```powershell
npm ci --prefix frontend
npm run build --prefix frontend
go test ./...
go install github.com/wailsapp/wails/v2/cmd/wails@v2.10.2
wails build
```

O executável, quando compilado com sucesso, fica em `build/bin`. O aplicativo opera localmente e não envia telemetria.

## Limitações

A leitura de sensores depende de um provedor WMI externo compatível. Não estão implementados integrações diretas de sensores e GPU, perfis personalizados, controles de hardware além de planos do Windows, benchmark gráfico 3D, benchmarks completos de CPU/GPU/RAM e outros testes de armazenamento, stress tests e notificações nativas, exportações PDF/HTML, bandeja, atualização automática ou integrações NVML/NVAPI/ADLX. O inventário de bateria é limitado aos campos reportados pelo WMI; não há monitoramento contínuo de bateria. As páginas correspondentes não executam operações. Não há testes de hardware específicos, medições de consumo da aplicação, auditoria de dependências ou validação para distribuição. Consulte `docs/STATUS.md`.

O instalador NSIS foi compilado e testado em instalação e desinstalação por usuário neste equipamento. Ele não está assinado e não constitui uma versão pronta para distribuição.

## Sinais de possíveis gargalos

A página Diagnóstico avalia seis amostras com intervalo de cerca de dez segundos: CPU total, RAM, utilização de cada GPU NVIDIA e contador PercentDiskTime do disco físico que contém C:. Quatro amostras a 90% ou mais geram um sinal de possível limitação, não um diagnóstico conclusivo. O contador de disco pode superar 100% com operações simultâneas. Leituras indisponíveis não são tratadas como zero. CPU total pode ocultar gargalos por núcleo; FPS, latência e discos sem associação a C: não são avaliados. A página Temperaturas reúne as leituras NVIDIA e do LibreHardwareMonitor quando disponíveis.
