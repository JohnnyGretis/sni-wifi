# SNI Wi-Fi : votre FX Pak Pro / SD2SNES sans le câble USB jusqu'au PC

[English](README.md) · **Français**

### ⬇️ [Télécharger SNI Wi-Fi pour Windows](https://github.com/JohnnyGretis/sni-wifi/releases/latest)

Ceci est une version dérivée (fork) non officielle de [SNI (Super Nintendo Interface)](https://github.com/alttpo/sni)
qui ajoute une chose : rejoindre une **FX Pak Pro / SD2SNES par le réseau de la maison**, au moyen d'un
[sd2snes+ Link](https://sd2snes.ludufre.com/link/?lang=fr) sur ESP32-S3. Vos trackers et outils continuent de
fonctionner avec SNI comme avant.

**En bref**

1. [Préparez la cartouche et le Link](#préparer-la-cartouche-et-le-link-une-seule-fois), y compris votre Wi-Fi (une
   seule fois).
2. [Lancez `sni.exe`](#lancer-sni-wi-fi) sur votre PC.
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
| Ordinateur | Windows 64 bits. Autres systèmes : [compiler soi-même](https://github.com/JohnnyGretis/sni-wifi/blob/main/BUILD.md), non testé |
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
* Le menu de la console peut être en français : option **Language** dans le menu.

## Lancer SNI Wi-Fi

1. [Téléchargez le zip](https://github.com/JohnnyGretis/sni-wifi/releases/latest) et décompressez-le. Rien à installer.
2. Fermez tout autre SNI ou QUsb2Snes.
3. Lancez `sni.exe`. Windows peut vous avertir, parce que le programme n'est pas signé.
4. Une icône apparaît près de l'horloge. Dans son menu **Devices**, la cartouche s'affiche sous
   `FX Pak Pro Wi-Fi (sd2snes.local:23074)`. Utilisez **Refresh** au besoin.

Il n'y a rien à configurer dans SNI : le Link est trouvé par son nom. La première détection peut prendre quelques
secondes, et après avoir éteint et rallumé la console, elle revient toute seule après une courte attente.

> [!IMPORTANT]
> **Un seul SNI peut tourner à la fois, et d'autres programmes fournissent le leur, sans Wi-Fi** (Archipelago, par
> exemple, peut le lancer tout seul). Lancez celui-ci **en premier**. Pour savoir lequel tourne, faites un clic droit
> sur l'icône : la première ligne de celui-ci contient **wifi**.

## Applications

### Deux façons : avec ou sans SNI

| | **Avec SNI Wi-Fi** | **Sans SNI** |
| --- | --- | --- |
| Comment | L'application parle à `sni.exe` sur votre PC, qui parle au Link | L'application parle directement au Link |
| Lancer `sni.exe` ? | **Oui**, en premier | Non |
| Fonctionne avec | PopTracker, EmoTracker, `manage_files`, `send_file`, Muffins | Les trackers web qui permettent de choisir l'hôte, comme Muffins |
| Host à entrer, si demandé | `localhost` | L'adresse IP affichée sur la console |

Sans SNI, une page web en `https://` ne peut rejoindre le Link que dans Chrome ou Edge, après avoir autorisé l'accès
au réseau local.

### Sans SNI, pas à pas

Rien à télécharger sur le PC. Exemple avec le tracker web Muffins :

1. Préparez le Link et son Wi-Fi ([une seule fois](#préparer-la-cartouche-et-le-link-une-seule-fois)), puis allumez
   la console.
2. Notez l'**adresse IP** du Link : au menu sd2snes+, appuyez sur **X** et ouvrez **Menu principal › Link › Wi-Fi**.
3. Lancez votre jeu.
4. Dans **Chrome**, ouvrez le [tracker Muffins](https://alttprtracker.mfns.dev/).
5. Mettez **Autotracking** à **Yes**, **Host** à l'adresse IP de l'étape 2 (au lieu de `localhost`) et **Port** à
   `23074`.
6. Cliquez sur **Launch Tracker**. Si Chrome demande l'accès à votre réseau local, cliquez sur **Autoriser**.

Le tracker indique alors qu'il est connecté à la SD2SNES, et devrait cocher vos objets à mesure que vous les trouvez.

* **Statut d'erreur ?** Vérifiez l'adresse IP, et que le PC est sur le même réseau que le Link. Firefox bloque ce genre
  de connexion : utilisez Chrome.
* L'adresse IP peut changer. Dans votre routeur, vous pouvez la réserver pour le Link afin qu'elle reste la même.

### Applications essayées

| Application | Connexion | Réglage |
| --- | --- | --- |
| [PopTracker](https://github.com/black-sliver/PopTracker) (suivi automatique) | par SNI Wi-Fi | Lancer `sni.exe` d'abord |
| [EmoTracker](https://github.com/EmoTracker-Community/EmoTracker) (suivi automatique) | par SNI Wi-Fi | Provider **SNI**, Address Space **SnesABus**, Memory Mapping **Auto** ([détails](#réglages-demotracker)) |
| [Tracker ALttPR Muffins](https://alttprtracker.mfns.dev/) (web, dans Chrome) | les deux façons | **Le Host compte**, [voir ci-dessous](#réglages-du-tracker-muffins) |
| `manage_files` et `send_file` (inclus) | par SNI Wi-Fi | Lancer `sni.exe` d'abord |

Ces applications ont été essayées sur du vrai matériel. Les autres applications compatibles avec SNI devraient
fonctionner aussi.

### Réglages d'EmoTracker

Lancez d'abord `sni.exe`, puis dans le menu de suivi automatique d'EmoTracker, choisissez :

| Réglage | Valeur |
| --- | --- |
| Provider | **SNI** |
| Device | **FX Pak Pro Wi-Fi** (`sd2snes.local:23074`) ; utilisez **Refresh** s'il n'apparaît pas |
| Address Space | **SnesABus** |
| Memory Mapping | **Auto** |

Cliquez ensuite sur **Start**. **Reset System** et **Reset to Menu** (retour au menu de la sd2snes) fonctionnent à
partir du même menu.

### Réglages du tracker Muffins

Utilisez **Chrome**, mettez **Autotracking** à **Yes** et **Port** à `23074`. Le **Host** dépend de la façon de se
connecter :

| Vous voulez | Host | SNI |
| --- | --- | --- |
| Passer par SNI Wi-Fi | `localhost` (la valeur par défaut) | `sni.exe` doit être **ouvert** |
| Aller directement au Link | l'**adresse IP** affichée sur la console (`sd2snes.local` peut aussi fonctionner) | pas nécessaire |

Un statut **error** avec `localhost` veut généralement dire que `sni.exe` n'est pas ouvert. Si le navigateur demande
l'accès à votre réseau local, acceptez.

### Gérer les fichiers

Le téléchargement inclut le [Super Nintendo File Manager](https://github.com/zig-for/snfm) (version 1.0.11), comme les
versions officielles de SNI. Lancez d'abord `sni.exe`, et laissez la console **au menu** pendant les transferts.

* `manage_files.exe` : parcourir la carte SD, envoyer, télécharger, renommer, supprimer.
* `send_file.exe` : glissez une ROM dessus pour l'envoyer et la lancer.

**Déplacer des fichiers :** le Link ne peut pas déplacer un fichier vers un autre dossier. Glissez-le vers votre
ordinateur, puis de l'ordinateur dans le dossier, et supprimez l'ancien.

Voir `snfm_user_manual.md` dans le téléchargement.

## Dépannage

| Problème | À vérifier |
| --- | --- |
| La cartouche n'apparaît pas | Console allumée, Link alimenté et sur le même réseau que le PC |
| Ça fonctionnait et ça a disparu | Un autre SNI a peut-être démarré à la place : cherchez **wifi** en haut du menu de l'icône, quittez-le et lancez celui-ci |
| Toujours rien | Dans PowerShell : `Test-NetConnection sd2snes.local -Port 23074`. En cas d'échec, [indiquez l'adresse IP](#réglages-de-sni) affichée sur la console |
| `sni.exe` dit qu'il ne peut pas démarrer | Un autre SNI est déjà ouvert |
| L'écriture en mémoire pendant une partie échoue | Il faut un jeu en cours sans puce spéciale, ou un jeu DSP |

Les journaux sont dans `%LOCALAPPDATA%\sni`. Joignez-les quand vous
[signalez un problème](https://github.com/JohnnyGretis/sni-wifi/issues).

### Réglages de SNI

Facultatifs. Dans `%LOCALAPPDATA%\sni\config.yaml` :

```yaml
# une adresse IP si votre réseau ne trouve pas sd2snes.local ; plusieurs entrées possibles, séparées par des virgules
fxpaklink_hosts: 192.168.1.50:23074
# désactiver le pilote Wi-Fi
fxpaklink_disable: false
```

Les variables d'environnement `SNI_FXPAKLINK_HOSTS` et `SNI_FXPAKLINK_DISABLE` font la même chose.

## Sécurité

> [!WARNING]
> Le Link n'a **aucun mot de passe**. Tout appareil de votre réseau peut lire et écrire la mémoire de la console
> et la carte SD à travers lui. Utilisez-le seulement sur un réseau de confiance et n'ouvrez jamais ses ports
> vers Internet.

* Sauvegardez votre carte SD, surtout vos parties, avant de vous fier aux transferts.
* Ne transférez pas de fichiers pendant qu'un jeu tourne.
* Le logiciel est fourni tel quel, sans garantie (voir la [licence](LICENSE)).

## Ce qui a été testé

Matériel utilisé : sd2snes Mk.III, firmware 3.0.1, Link 1.0.0, Windows 11. Pas encore essayés : la FX Pak Pro, les
longues parties, Archipelago. Vos retours avec d'autres configurations sont bienvenus dans les
[issues](https://github.com/JohnnyGretis/sni-wifi/issues).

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
| Interfaces gRPC et usb2snes de SNI | non couvert | oui |
| Reconnexion après avoir éteint et rallumé la console | connexion coupée seulement | oui, après une courte attente |
| Connexion USB d'origine (détection, liste des fichiers) | non couvert | oui |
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
