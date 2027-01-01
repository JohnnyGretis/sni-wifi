# SNI Wi-Fi : votre FX Pak Pro / SD2SNES sans le câble USB jusqu'au PC

[English](README.md) · **Français**

### ⬇️ [Télécharger SNI Wi-Fi (Windows et Linux)](https://github.com/JohnnyGretis/sni-wifi/releases/latest)

Ceci est une version dérivée (fork) non officielle de [SNI (Super Nintendo Interface)](https://github.com/alttpo/sni)
qui ajoute une chose : rejoindre une **FX Pak Pro / SD2SNES par le réseau de la maison**, au moyen d'un
[sd2snes+ Link](https://sd2snes.ludufre.com/link/?lang=fr) sur ESP32-S3. Vos trackers et outils continuent de
fonctionner avec SNI comme avant.

**En bref**

1. [Préparez la cartouche et le Link](#préparer-la-cartouche-et-le-link-une-seule-fois), y compris votre Wi-Fi (une
   seule fois).
2. [Lancez SNI Wi-Fi](#lancer-sni-wi-fi) sur votre PC (`sni.exe` sous Windows, `./sni` sous Linux).
3. [Ouvrez votre application](#applications) : tracker, gestionnaire de fichiers, etc.

**Sommaire :** [Deux façons de brancher](#deux-façons-de-brancher) · [Ce qu'il faut](#ce-quil-faut) ·
[Préparation](#préparer-la-cartouche-et-le-link-une-seule-fois) · [Lancement](#lancer-sni-wi-fi) ·
[Applications](#applications) · [Dépannage](#dépannage) · [Sécurité](#sécurité) · [Ce qui a été testé](#ce-qui-a-été-testé)

> [!NOTE]
> Ce projet n'est ni affilié ni approuvé par les auteurs de SNI ou du sd2snes+ Link.
> Signalez les problèmes du pilote Wi-Fi [ici](https://github.com/JohnnyGretis/sni-wifi/issues), pas chez eux.

## Deux façons de brancher

| Connexion | Le chemin |
| --- | --- |
| 📶 **Wi-Fi** (nouveau) | Votre PC avec SNI → votre réseau Wi-Fi → sd2snes+ Link **branché sur la cartouche** |
| 🔌 **Câble USB** (comme avant) | Votre PC avec SNI → câble USB → cartouche |

Un seul des deux à la fois : le Link et le câble utilisent le même port de la cartouche. Avec le câble, la cartouche
apparaît comme « FX Pak Pro USB (COM…) ». Aucun réglage à changer.

**Et l'ESP32 dans la cartouche ?** Certaines personnes ont commencé à bricoler des mods pour installer l'ESP32 à
l'intérieur de la FX Pak, et il y aura peut-être un jour une révision avec le Wi-Fi intégré. Rien d'officiel pour
l'instant. Ces versions devraient fonctionner avec ce SNI **si elles parlent le même protocole que le sd2snes+ Link**,
mais aucune n'a été testée.

> [!WARNING]
> Modifier votre cartouche est **à vos propres risques**. L'auteur de ce projet n'assume aucune responsabilité pour les
> dommages, et une modification peut annuler votre garantie.

## Ce qu'il faut

| | |
| --- | --- |
| Cartouche | FX Pak Pro ou SD2SNES avec le [firmware sd2snes+](https://github.com/ludufre/sd2snes) **3.0 ou plus récent** |
| Carte | **ESP32-S3 N16R8** à deux ports USB-C |
| Alimentation | Chargeur USB 5 V (1 A recommandé) avec son câble |
| Câble | De la carte à la cartouche (USB-C vers micro-USB sur la photo officielle) |
| Ordinateur | Windows 64 bits, ou Linux (expérimental). Autres systèmes : [compiler soi-même](https://github.com/JohnnyGretis/sni-wifi/blob/main/BUILD.md), non testé |
| Réseau | Un Wi-Fi de maison en 2,4 GHz, avec le PC sur le même réseau |

## Préparer la cartouche et le Link (une seule fois)

> [!IMPORTANT]
> SNI ne demande jamais votre Wi-Fi. Le nom du réseau et le mot de passe s'entrent **dans le Link (la carte
> ESP32-S3)**, à partir de la console. Tant que ce n'est pas fait, SNI ne peut pas trouver la cartouche en Wi-Fi.

Voici un résumé des guides officiels sd2snes+ de [ludufre](https://github.com/ludufre/sd2snes).
**Suivez-les si quelque chose diffère :** [firmware](https://sd2snes.ludufre.com/?lang=fr#comecar) ·
[installation du Link, avec photos](https://sd2snes.ludufre.com/link/install/?lang=fr).

### 1. Le firmware sd2snes+ sur la carte SD

1. Faites une copie de sauvegarde de votre carte SD.
2. Téléchargez le paquet complet sur le [site sd2snes+](https://sd2snes.ludufre.com/?lang=fr#downloads).
3. Copiez **tout** le contenu du zip à la racine de la carte SD, en remplaçant les fichiers si on vous le demande.
   Selon le site, vos ROM et vos sauvegardes restent.
4. Remettez la carte et allumez la console.

Certains jeux à puce spéciale demandent aussi des fichiers BIOS que vous fournissez vous-même : voir le site.

### 2. Programmer la carte ESP32-S3

Rien à souder.

1. Sur un ordinateur, ouvrez l'[installateur](https://sd2snes.ludufre.com/link/install/?lang=fr) dans Chrome, Edge ou
   Opera et cliquez sur **Connecter et flasher**.
2. Branchez la carte à l'ordinateur par son port **COM** (ou UART) et choisissez le nouveau port qui apparaît.
3. Choisissez **Install sd2snes+ Link**. Sur une carte neuve, cochez **Erase device**. Cliquez sur **Install** et
   attendez.

Aucun nouveau port ? Essayez un autre câble (certains ne font que charger) ou installez le pilote USB de la carte. Si
la connexion échoue, maintenez **BOOT**, appuyez puis relâchez **RST**, relâchez **BOOT** et réessayez.

### 3. Brancher

* Le port **USB** (OTG) de la carte va au **port USB de la cartouche**.
* Le port **COM** (UART) de la carte va au **chargeur 5 V** : c'est ce qui alimente le Link.

### 4. Mettre votre Wi-Fi dans le Link

1. Allumez la console. Au menu sd2snes+, appuyez sur **X** et ouvrez **Menu principal › Link › Wi-Fi**.
2. Choisissez **Chercher des réseaux** et sélectionnez le vôtre.
3. Tapez le mot de passe avec le clavier à l'écran et validez.
4. En quelques secondes, l'écran affiche le réseau, l'**adresse IP** et le signal.

Bon à savoir :

* L'ESP32-S3 se connecte seulement au Wi-Fi **2,4 GHz**, pas au 5 GHz.
* Votre ordinateur doit être sur le **même réseau de la maison** que le Link. Les réseaux « invité » le bloquent
  souvent.
* Si le Link ne connaît aucun réseau, après environ 30 s il en crée un, nommé `sd2snes-XXXX`. Connectez-y un
  téléphone et ouvrez `http://192.168.4.1` pour configurer votre Wi-Fi.
* Gardez le Link à jour, à partir de la console : **Menu principal › Link › Mises à jour du firmware**. Avec le Link
  1.1.0 ou plus récent, la lecture de la mémoire est beaucoup plus rapide.
* Le menu de la console peut être en français : option **Language** dans le menu.

## Lancer SNI Wi-Fi

### Quel fichier télécharger ?

Sur la [page des versions](https://github.com/JohnnyGretis/sni-wifi/releases/latest) :

| Votre ordinateur | Fichier |
| --- | --- |
| **Windows** 64 bits | `sni-wifi-v0.1.4-windows-amd64.zip` |
| **Linux** PC avec bureau (expérimental) | `sni-wifi-v0.1.4-linux-amd64.tar.xz` |
| **Linux** PC, terminal seulement (expérimental) | `sni-wifi-v0.1.4-linux-amd64-notray.tar.xz` |
| **Linux** carte ARM 64 bits, sans gestionnaire de fichiers (expérimental) | `sni-wifi-v0.1.4-linux-arm64.tar.xz` ou `...-arm64-notray.tar.xz` |

Rien à installer : décompressez, puis lancez `sni.exe` (Windows) ou `./sni` (Linux).

### Windows

1. Décompressez le zip.
2. Fermez tout autre SNI ou QUsb2Snes.
3. Lancez `sni.exe`. Windows peut vous avertir, parce que le programme n'est pas signé.
4. Une icône apparaît près de l'horloge. Dans son menu **Devices**, la cartouche s'affiche sous
   `FX Pak Pro Wi-Fi (sd2snes.local:23074)`. Utilisez **Refresh** au besoin.

Il n'y a rien à configurer dans SNI : il trouve le Link tout seul, d'habitude en moins d'une seconde. Après avoir
éteint et rallumé la console, elle revient toute seule après une courte attente.

### Un autre nom, ou plusieurs consoles

À partir de la version 1.2 du Link, sa page web permet de changer son nom (**Nom du Link sur le réseau**). SNI trouve
tout seul chaque Link, peu importe son nom :

* **Après un changement de nom**, il n'y a rien à faire. Si SNI est déjà ouvert, attendez une dizaine de secondes. Mais
  si vous donnez à un Link l'ancien nom d'un autre, choisissez de nouveau la console dans votre application.
* **Plusieurs consoles** apparaissent toutes dans le menu **Devices**. Donnez un nom différent à chaque Link pour les
  reconnaître, puis choisissez la bonne dans votre application. `send_file` ne permet pas de choisir, il prend la
  première : utilisez plutôt `manage_files`.
* **Pour n'en utiliser qu'une**, écrivez son nom dans les [réglages](#réglages-de-sni).

### Le menu de l'icône

Un clic droit sur l'icône près de l'horloge montre :

* une ligne sur la connexion (`Wi-Fi` ou `USB`), avec le firmware de la cartouche et, en Wi-Fi, la version du Link ;
* **Reset to menu** (Windows) : retourne au menu de la console ;
* **Reset game** (Windows) : redémarre le jeu en cours.

Avant un reset, SNI pose la question : ce qui n'est pas sauvegardé est perdu. S'il trouve plus d'une console, il
demande aussi laquelle. Ces deux choix sont grisés quand aucune console n'est trouvée.

### Les fenêtres de SNI

Sous Windows, SNI ouvre une petite fenêtre :

* pendant l'envoi d'un fichier : une barre de progression, si l'envoi dure plus d'une seconde ;
* à la fin de l'envoi : **File sent**, ou ce qui n'a pas marché et quoi faire ;
* quand la console ne répond plus, puis quand elle revient. En Wi-Fi, la fenêtre donne le nom et l'adresse du Link, et
  SNI s'en aperçoit quand une application se sert de la console.

> [!IMPORTANT]
> **Un seul SNI peut tourner à la fois, et d'autres programmes fournissent le leur, sans Wi-Fi** (Archipelago, par
> exemple, peut le lancer tout seul). Lancez celui-ci **en premier**. Pour savoir lequel tourne, faites un clic droit
> sur l'icône : la première ligne de celui-ci contient **wifi**.

### Linux (expérimental)

Les versions `notray` n'ont pas d'icône près de l'horloge : elles fonctionnent dans un terminal.

```
tar xf sni-wifi-*-linux-amd64.tar.xz
cd sni-wifi-*-linux-amd64
./sni
```

Les réglages sont dans `~/.config/sni/config.yaml` (ou `~/.sni` si ce dossier existe déjà). Si la cartouche n'est pas
trouvée, indiquez l'adresse du Link : `SNI_FXPAKLINK_HOSTS=192.168.1.50:23074 ./sni` (celle affichée sur la console).

Sous Ubuntu, `manage_files` peut demander deux bibliothèques : `sudo apt install libsm6 libice6`. Dans Ubuntu sous
Windows (WSL), SNI ne peut pas trouver le Link tout seul : indiquez l'adresse.

Sous Linux, il n'y a pas de barre de progression, les avis sont des notifications, et le menu n'a pas **Reset to
menu** ni **Reset game** : utilisez le reset de votre application.

Ces versions sont nouvelles. Les deux versions `amd64` ont été lancées dans Ubuntu 24.04 sous Windows et sur un
serveur Ubuntu 24.04 sans bureau. Sur le serveur, la version `notray` a trouvé la cartouche par son nom, envoyé des
fichiers puis les a relus à l'identique, et lu la mémoire. Une version antérieure a aussi lu et écrit la mémoire
pendant une partie. L'icône et ses notifications sur un bureau Linux, les cartes ARM et le câble USB sous Linux n'ont
pas été essayés.

## Applications

**Ouvrez `sni.exe` en premier, puis votre application. C'est tout.**

| Application | Réglage |
| --- | --- |
| [PopTracker](https://github.com/black-sliver/PopTracker) (suivi automatique) | Rien de spécial |
| [EmoTracker](https://github.com/EmoTracker-Community/EmoTracker) (suivi automatique) | Provider **SNI**, Address Space **SnesABus**, Memory Mapping **Auto** ([détails](#réglages-demotracker)) |
| [Tracker ALttPR Muffins](https://alttprtracker.mfns.dev/) (web, dans Chrome, Edge, Firefox ou Brave) | Garder le Host `localhost` ([détails](#réglages-du-tracker-muffins)) |
| [LiveSplit](https://livesplit.org/) (autosplitter) | Rien de spécial |
| [Archipelago](https://archipelago.gg/), SNI Client | Utiliser ce `sni.exe` dans le dossier `SNI` d'Archipelago ([détails](#archipelago)) |
| Multiworld de [samus.link](https://samus.link/) (*Super Metroid* et *A Link to the Past* combinés) | Cliquer sur **Connect** dans la page de la partie ([détails](#samuslink-multiworld)) |
| `manage_files` et `send_file` (inclus) | Rien de spécial |

Ces applications ont été essayées sur du vrai matériel, sous Windows. Les autres applications compatibles avec SNI
devraient fonctionner aussi, et vous pouvez en utiliser plusieurs en même temps.

### Réglages d'EmoTracker

Lancez d'abord `sni.exe`, puis dans le menu de suivi automatique d'EmoTracker, choisissez :

| Réglage | Valeur |
| --- | --- |
| Provider | **SNI** |
| Device | **FX Pak Pro Wi-Fi** (`sd2snes.local:23074`, ou le nom de votre Link) ; utilisez **Refresh** s'il n'apparaît pas |
| Address Space | **SnesABus** |
| Memory Mapping | **Auto** |

Cliquez ensuite sur **Start**. **Reset System** et **Reset to Menu** (retour au menu de la sd2snes) fonctionnent à
partir du même menu.

### Réglages du tracker Muffins

Lancez d'abord `sni.exe`, puis ouvrez le tracker dans **Chrome**, **Edge**, **Firefox** ou **Brave** :

| Réglage | Valeur |
| --- | --- |
| Autotracking | **Yes** |
| Host | `localhost` (la valeur par défaut) |
| Port | `23074` (la valeur par défaut) |

Cliquez ensuite sur **Launch Tracker**. La première fois, le navigateur demande d'« accéder à d'autres applis et services sur cet appareil » : cliquez sur
**Autoriser**, sinon le tracker ne peut pas joindre SNI. Un statut **error** veut généralement dire que `sni.exe` n'est
pas ouvert.

### Archipelago

Archipelago lance son propre SNI, qui n'a pas le Wi-Fi. Utilisez plutôt celui-ci, de l'une de ces deux façons :

* lancer ce `sni.exe` **avant** le SNI Client d'Archipelago, ou
* remplacer le `sni.exe` du dossier `SNI` d'Archipelago (en général `C:\ProgramData\Archipelago\SNI`) par celui-ci. Gardez
  d'abord une copie de l'original.

Ensuite, dans le SNI Client, tapez `/snes` **une seule fois** et attendez : il s'attache à la cartouche et, avec une ROM
Archipelago lancée, la reconnaît. Connectez-vous à votre serveur comme d'habitude.

Essayé avec une partie de *A Link to the Past* à un joueur : la ROM a été envoyée en Wi-Fi avec `send_file`, les coffres
ont été lus pendant la partie, et un objet envoyé par le serveur est arrivé dans le jeu. Juste après la connexion, le
client peut afficher `Error reading … received 0` ; il se reconnecte tout seul.

### samus.link (multiworld)

[samus.link](https://samus.link/) combine *Super Metroid* et *A Link to the Past* en un seul jeu, où plusieurs joueurs
trouvent des objets les uns pour les autres. Sa page cherche SNI toute seule :

1. Lancez `sni.exe`.
2. Sur [samus.link](https://samus.link/configure), créez une partie avec **Game mode** réglé sur **Multiworld**, ou ouvrez
   le lien qu'on vous a donné. Cliquez sur **Register** sous votre nom, choisissez vos deux ROM, puis **Download ROM**.
3. Envoyez cette ROM avec `send_file`, puis allez à l'écran de choix de la partie dans le jeu.
4. De retour sur la page, cliquez sur **Connect**. Si le navigateur demande une permission, autorisez-la. La page affiche
   alors **Multiworld session running** : gardez-la ouverte pendant que vous jouez.
5. **Fermez la page quand vous arrêtez de jouer à ce jeu.** Tant qu'elle est ouverte, elle continue d'écrire les objets
   reçus dans la mémoire de sauvegarde de la console, peu importe ce qui y tourne. La sauvegarde d'un autre jeu pourrait
   être abîmée.

Essayé par une seule personne dans une partie à deux joueurs : un objet a été envoyé à l'autre joueur, puis 95 objets
sont arrivés d'un coup, sans aucune perte. Deux consoles qui jouent ensemble n'ont pas été essayées.

### Émulateurs

SNI fonctionne aussi avec un émulateur, comme le SNI original. Essayé avec **snes9x-rr** et un tracker web
d'*A Link to the Past* :

1. Lancez `sni.exe`, puis ouvrez votre jeu dans snes9x-rr.
2. Dans le menu **Emulation**, décochez **Pause When Inactive**. Sinon le jeu s'arrête dès que vous cliquez ailleurs,
   et le tracker décroche.
3. Choisissez **File › Lua Scripting › New Lua Script Window**, puis **Browse** : prenez `Connector.lua` dans le
   dossier `lua` de SNI.
4. Cliquez sur **Run**. Le menu de SNI dit alors `Emulator: Snes9x - connected`.

Le jeu en pause (un menu de l'émulateur ouvert, par exemple) coupe la liaison. Elle revient une dizaine de secondes
après que le jeu repart.

**Reset game** reste grisé avec snes9x : utilisez **File › Reset Game** dans l'émulateur. Avec RetroArch, BizHawk ou un
émulateur NWA, il devrait fonctionner quand aucune console n'est trouvée, mais ça n'a pas été essayé.

### Gérer les fichiers

Le téléchargement inclut le [Super Nintendo File Manager](https://github.com/zig-for/snfm) (version 1.0.11), comme les
versions officielles de SNI. Lancez d'abord `sni.exe`, et laissez la console **au menu** pendant les transferts.

* `manage_files.exe` : parcourir la carte SD, envoyer, télécharger, renommer, supprimer.
* `send_file.exe` : glissez une ROM dessus pour l'envoyer et la lancer.

**Les fichiers envoyés sont vérifiés :** SNI relit chaque fichier sur la carte et le compare. C'est environ deux fois
plus long (environ 18 secondes pour une ROM de 4 Mo). Si le fichier n'est pas arrivé intact, le transfert échoue :
renvoyez-le.

**Déplacer des fichiers :** le Link ne peut pas déplacer un fichier vers un autre dossier. Glissez-le vers votre
ordinateur, puis de l'ordinateur dans le dossier, et supprimez l'ancien.

Voir `snfm_user_manual.md` dans le téléchargement.

## Dépannage

| Problème | À vérifier |
| --- | --- |
| La cartouche n'apparaît pas | Console allumée, Link alimenté et sur le même réseau que le PC |
| Ça fonctionnait et ça a disparu | Un autre SNI a peut-être démarré à la place : cherchez **wifi** en haut du menu de l'icône, quittez-le et lancez celui-ci |
| Toujours rien | Sous Windows, dans PowerShell : `Test-NetConnection sd2snes.local -Port 23074` (avec le nom de votre Link, si vous l'avez changé). En cas d'échec, [indiquez l'adresse IP](#réglages-de-sni) affichée sur la console |
| `sni.exe` dit qu'il ne peut pas démarrer | Un autre SNI est déjà ouvert |
| L'écriture en mémoire pendant une partie échoue | Il faut un jeu en cours sans puce spéciale, ou un jeu DSP |
| L'envoi d'une ROM échoue, ou SNI dit « Turn off the Link's radio » | Le Link refuse les fichiers pendant que sa radio joue. Éteignez la radio. Si c'est encore refusé, éteignez et rallumez la console |
| SNI dit que le fichier sur la carte est différent, ou qu'il n'a pas pu être vérifié | Renvoyez-le, radio du Link éteinte. Si ça continue, vérifiez la carte SD |
| Aucune notification n'apparaît | Le mode « Ne pas déranger » de Windows les cache (une lune ou « zz » près de l'horloge) |

Les journaux sont dans `%LOCALAPPDATA%\sni` sous Windows et `~/.config/sni` sous Linux. Joignez-les quand vous
[signalez un problème](https://github.com/JohnnyGretis/sni-wifi/issues).

### Réglages de SNI

Facultatifs. Dans `%LOCALAPPDATA%\sni\config.yaml` (Linux : `~/.config/sni/config.yaml`). Relancez SNI après un
changement.

```yaml
# sd2snes.local:23074 (par défaut) : SNI trouve tout seul chaque Link, peu importe son nom
# autre chose : SNI utilise seulement ce qui est écrit ici, des noms ou des adresses IP, séparés par des virgules
fxpaklink_hosts: 192.168.1.50:23074
# désactiver le pilote Wi-Fi
fxpaklink_disable: false
# false : ne pas relire les fichiers envoyés pour les vérifier (transferts plus rapides)
fxpaklink_verify_files: true
```

Les variables d'environnement `SNI_FXPAKLINK_HOSTS`, `SNI_FXPAKLINK_DISABLE` et `SNI_FXPAKLINK_VERIFY_FILES` font
la même chose.

## Sécurité

> [!WARNING]
> Le Link n'a **aucun mot de passe**. Tout appareil de votre réseau peut lire et écrire la mémoire de la console
> et la carte SD à travers lui. Utilisez-le seulement sur un réseau de confiance et n'ouvrez jamais ses ports
> vers Internet.

* Sauvegardez votre carte SD, surtout vos parties, avant de vous fier aux transferts.
* Ne transférez pas de fichiers pendant qu'un jeu tourne.
* Le logiciel est fourni tel quel, sans garantie (voir la [licence](LICENSE)).

## Ce qui a été testé

Matériel utilisé : sd2snes Mk.III, c'est-à-dire la FX Pak Pro (le même appareil sous deux noms), firmware 3.0.1 à
3.1 et la bêta 3.2b6, Link 1.0.0 à 1.1.0 et la bêta 1.2b6, Windows 11. La liste ci-dessous concerne Windows ; pour
Linux, voir [Linux](#linux-expérimental). Pas encore essayée : l'ancienne sd2snes Mk.II. Vos retours avec d'autres
configurations sont bienvenus dans les [issues](https://github.com/JohnnyGretis/sni-wifi/issues).

Une partie complète de deux heures d'*A Link to the Past* (un randomizer avec musique MSU-1) a été jouée en Wi-Fi avec
EmoTracker, LiveSplit et un overlay OBS branchés en même temps, avec le Link 1.1.0. Une lecture prenait d'habitude
environ 10 ms, le jeu est resté à 60 images par seconde, et LiveSplit s'est arrêté tout seul à la fin. De temps en
temps, il y a une pause d'environ une demi-seconde ; une fois, tout a attendu 2 s, puis a repris tout seul. Une ROM
complète de 4 Mio relue depuis la cartouche était identique au fichier.

La lecture des 128 Kio de mémoire de travail a pris environ 0,5 s. Un fichier de 2 Mio a été envoyé à environ
600 Kio/s puis relu, identique, à environ 550 Kio/s ; la vitesse dépend de votre Wi-Fi.

<details>
<summary>Liste détaillée</summary>

| Fonction | Tests automatisés (Link simulé) | Matériel réel |
| --- | --- | --- |
| Détection, informations | oui | oui |
| Lecture de la mémoire | oui | oui |
| Liste des dossiers | oui | oui |
| Envoyer et télécharger des fichiers (avec `manage_files`) | oui | oui |
| Créer des dossiers, renommer, supprimer | oui | oui |
| Lancer un jeu, reset, menu | oui | oui |
| Envoyer et lancer une ROM avec `send_file` | non couvert | oui |
| Écriture en mémoire pendant une partie (WRAM) | oui | oui |
| Écriture dans la sauvegarde (SRAM) | oui | oui |
| Interfaces gRPC et usb2snes de SNI | usb2snes seulement : écritures en mémoire et envois | oui |
| Plusieurs applications en même temps (tracker, autosplitter, overlay) | oui | oui |
| SNI Client d'Archipelago (*A Link to the Past*, un et deux joueurs) : coffres lus, objets envoyés et reçus | non couvert | oui |
| Multiworld de samus.link (une seule personne dans une partie à deux joueurs) : objets envoyés et reçus | non couvert | oui |
| Link avec un autre nom, plusieurs Links en même temps | oui | un vrai Link : avec un autre nom, et à côté de deux Links simulés |
| Reconnexion après avoir éteint et rallumé la console | connexion coupée seulement | oui, après une courte attente |
| Link débranché pendant une partie, puis rebranché | Link silencieux | oui : les lectures échouent après 5 s, tout reprend environ 13 s après le retour du Link sur le Wi-Fi |
| Notifications (fichier refusé, console perdue puis retrouvée) | oui | oui |
| Connexion USB d'origine (détection, mémoire, fichiers) | non couvert | oui |
| Déplacer vers un autre dossier | refusé | **impossible** |

</details>

## Pour les développeurs

Le pilote est dans `devices/snes/drivers/fxpaklink`, avec sa
[documentation](https://github.com/JohnnyGretis/sni-wifi/blob/main/devices/snes/drivers/fxpaklink/README.md) (en
anglais) et ses tests :

```
go test ./devices/snes/drivers/fxpaklink/
```

Le manuel d'origine de SNI, avec les interfaces gRPC et usb2snes, est dans [README.sni.md](README.sni.md).

## Crédits

* [SNI](https://github.com/alttpo/sni) par jsd1982 et les contributeurs d'ALttPO, qui fait tout le vrai travail.
* [Super Nintendo File Manager](https://github.com/zig-for/snfm) par zig-for (MIT), inclus sans modification dans le
  téléchargement.
* [sd2snes+ et sd2snes+ Link](https://sd2snes.ludufre.com/?lang=fr) par ludufre.
* [sd2snes](https://github.com/mrehkopf/sd2snes) par mrehkopf.

Le pilote Wi-Fi a été écrit avec l'aide de Claude (Anthropic).

## Licence

[MIT](LICENSE), comme SNI.
