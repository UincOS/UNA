# Gerenciador de Pacotes UNA
> **© 2026 Altha36. Licenciado sob a licença GNU General Public License v3 (GPL-3.0-or-later).**

### ⚠️ Aviso de Marca Registrada (Trademark)
Os nomes **UNA**, **Altha36**, **GatiHost** e **UincOS** são marcas registradas pertencentes ao criador do projeto. Embora o código-fonte seja livre e aberto sob a GPLv3, você **não pode** usar esses nomes ou logotipos em versões modificadas ou forks distribuídos a terceiros sem permissão explícita. Versões modificadas devem obrigatoriamente mudar de nome e de identidade visual (rebrand).

![Altha36](https://img.shields.io/badge/Altha36-Project-feca74?style=for-the-badge&labelColor=202020)
![GPL-3.0](https://img.shields.io/badge/License-GPL_v3-feca74?style=for-the-badge&labelColor=202020)
![UNA](https://img.shields.io/badge/UNA-007bff?style=for-the-badge&labelColor=202020)
![Go Version](https://img.shields.io/badge/go-1.24+-blue?style=for-the-badge&logo=go)

🌐 *Read this in [English](README.md).*

---

### LICENÇA & POLÍTICAS

> Este projeto está licenciado sob a **Altha Source License v2.0 (ASL-2.0)**. Embora o código-fonte esteja disponível para auditoria, compilações pessoais e uso comercial não concorrente, **a competição comercial é estritamente restrita** dentro de nichos específicos (como repositórios pagos ou integração comercial em sistemas operacionais).
>
> Por favor, consulte o arquivo [**NOTICE.txt**](NOTICE.txt) para a designação completa do **Serviço Primário** e escopos comerciais proibidos. A redistribuição comercial não autorizada ou a criação de forks competitivos constitui uma violação dos termos da licença.

---

O **UNA** é um gerenciador de pacotes de última geração e alto desempenho, desenvolvido do zero em Go. Criado como o núcleo do ecossistema **Altha36** e do **UincOS**, o UNA une a simplicidade com a velocidade de ponta.

Ele foi projetado para ser **atômico, isolado e incrivelmente rápido**, garantindo que seu sistema permaneça limpo enquanto seus aplicativos rodam com desempenho nativo.

---

## Principais Recursos

### ⚡ Extração de Stream na Velocidade Arch
Ao contrário dos gerenciadores tradicionais que baixam, salvam e depois extraem, o UNA utiliza um **Stream-Based Engine**. Usando o `io.TeeReader`, calcula o hash, extrai os pacotes em uma única etapa, diretamente da rede para o disco, maximizando a eficiência de I/O.

### Segurança Atômica & Integridade
* **Movimentação Atômica:** As instalações são preparadas em um diretório "sombra". O aplicativo só se torna oficial depois que a integridade é verificada e um comando `os.Rename` final é executado.
* **Validação SHA-256:** Cada byte é verificado contra um hash fornecido pelo repositório para evitar corrupção ou adulteração.
* **Bloqueio de Gravação:** Um mecanismo de bloqueio especializado (`/tmp/una.lock`) que impede operações de gravação simultâneas, protegendo seus metadados contra corrupção.

### Gerenciamento de Dependências Superior
O UNA resolve o "Dependency Hell" sem o peso de Flatpaks ou Snaps:
* **Isolamento de LD_LIBRARY_PATH:** Cada aplicativo carrega suas próprias bibliotecas necessárias, injetadas em tempo de execução.
* **Integração com o Sistema:** Cria um link dos binários em `/usr/local/bin` e atalhos `.desktop` para o menu de aplicativos.

## Configurando & Compilando

*Nota: O UNA está atualmente em desenvolvimento ativo. Use por sua conta e risco.*

```bash
# Pré-requisitos
# Para compilar o UNA, você precisará do Go e do Make instalados em seu sistema.

# 1. Prepare o ambiente para o UNA
sudo mkdir -p /opt/una /etc/una
echo '[
  {
    "url": "https://raw.githubusercontent.com/UincOS/Packages/",
    "branch": "stable"
  }
]' | sudo tee /etc/una/sources.json > /dev/null
```

```bash
# 2. Clone o repositório
git clone [https://github.com/UincOS/UNA.git](https://github.com/UincOS/UNA.git)
cd UNA
```

```bash
# 3. Compile o binário
make una
```

### Instalando

```bash
# Instala o una no caminho local do sistema com permissões de execução
sudo install -m 755 dist/una /usr/local/bin/
```
```bash
# Instala o una no caminho global do sistema com permissões de execução
sudo install -m 755 dist/una /usr/bin/
```