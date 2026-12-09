# SNI Wi-Fi : votre FX Pak Pro / SD2SNES sans le câble USB jusqu'au PC

[English](README.md) · **Français**

Ceci est une version dérivée (fork) non officielle de [SNI (Super Nintendo Interface)](https://github.com/alttpo/sni)
qui ajoute une chose : rejoindre une **FX Pak Pro / SD2SNES par votre réseau local**, au moyen d'un
[sd2snes+ Link](https://sd2snes.ludufre.com/link/?lang=fr) sur ESP32-S3.

Les applications qui fonctionnent déjà avec SNI continuent de fonctionner telles quelles.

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

> [!NOTE]
> Ce projet n'est ni affilié ni approuvé par les auteurs de SNI ou du sd2snes+ Link.
> Signalez les problèmes du pilote Wi-Fi ici, pas chez eux.

## Ce qu'il faut

| | |
| --- | --- |
| Cartouche | FX Pak Pro ou SD2SNES avec le [firmware sd2snes+](https://github.com/ludufre/sd2snes) 3.0 ou plus récent |
| Lien Wi-Fi | Carte ESP32-S3 N16R8 programmée comme [sd2snes+ Link](https://sd2snes.ludufre.com/link/?lang=fr) |
| Ordinateur | Windows (téléchargement fourni). Autres systèmes : [compiler soi-même](BUILD.md), non testé |

## Préparer la cartouche et le Link (une seule fois)

> [!IMPORTANT]
> SNI ne demande jamais votre Wi-Fi. Le nom du réseau et le mot de passe s'entrent **dans le Link (la carte
> ESP32-S3)**, à partir de la console. Tant que ce n'est pas fait, SNI ne peut pas trouver la cartouche en Wi-Fi.

Voici un résumé des guides officiels sd2snes+ de [ludufre](https://github.com/ludufre/sd2snes).
**Suivez-les si quelque chose diffère :** [firmware](https://sd2snes.ludufre.com/?lang=fr#comecar) ·
[installation du Link, avec photos](https://sd2snes.ludufre.com/link/install/?lang=fr).

### 1. Le firmware sd2snes+ sur la carte SD (3.0 ou plus récent)

1. Faites une copie de sauvegarde de votre carte SD.
2. Téléchargez le paquet complet sur le [site sd2snes+](https://sd2snes.ludufre.com/?lang=fr#downloads).
3. Copiez **tout** le contenu du zip à la racine de la carte SD, en remplaçant les fichiers si on vous le demande.
   Selon le site, vos ROM et vos sauvegardes restent.
4. Remettez la carte et allumez la console.

Certains jeux à puce spéciale demandent aussi des fichiers BIOS que vous fournissez vous-même : voir le site.

### 2. Programmer la carte ESP32-S3

Il vous faut une carte **ESP32-S3 N16R8** à deux ports USB-C, un chargeur USB 5 V (1 A recommandé) avec son câble,
et un câble de la carte à la cartouche (USB-C vers micro-USB sur la photo officielle). Rien à souder.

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

* L'ESP32-S3 se connecte seulement au Wi-Fi **2,4 GHz**, pas au 5 GHz.
* Votre ordinateur doit être sur le **même réseau de la maison** que le Link. Les réseaux « invité » le bloquent
  souvent.
* Si le Link ne connaît aucun réseau, après environ 30 s il en crée un, nommé `sd2snes-XXXX`. Connectez-y un
  téléphone et ouvrez `http://192.168.4.1` pour configurer votre Wi-Fi.

Le menu de la console peut être en français : option **Language** dans le menu.

## Démarrage rapide

1. Préparez la cartouche, le Link et son Wi-Fi (ci-dessus).
2. Téléchargez le zip sur la [page Releases](../../releases) et décompressez-le.
3. Fermez tout autre SNI ou QUsb2Snes.
4. Lancez `sni.exe`. Une icône apparaît près de l'horloge, et la cartouche s'affiche sous
   `FX Pak Pro Wi-Fi (sd2snes.local:23074)`.
5. Lancez votre application.

Il n'y a rien à configurer dans SNI : le Link est trouvé par son nom, `sd2snes.local`. La première détection peut
prendre quelques secondes.

### Gérer les fichiers

Comme les versions officielles de SNI, le téléchargement inclut le [Super Nintendo File Manager](https://github.com/zig-for/snfm)
(version 1.0.11) : `manage_files.exe` pour parcourir la carte SD et `send_file.exe` pour envoyer et lancer une ROM.
Lancez d'abord `sni.exe`, puis ouvrez-les. Laissez la console **au menu** pendant les transferts.
Voir `snfm_user_manual.md` dans le téléchargement.

### Avec Archipelago

Archipelago fournit son propre `sni.exe`, sans Wi-Fi, et un seul SNI peut tourner à la fois. Lancez celui-ci en
premier, ou fermez l'autre par son icône.

### Essayé avec

| Application | Comment elle se connecte |
| --- | --- |
| [PopTracker](https://github.com/black-sliver/PopTracker) (suivi automatique) | par SNI Wi-Fi |
| [EmoTracker](https://github.com/EmoTracker-Community/EmoTracker) (suivi automatique) | par SNI Wi-Fi, réglages ci-dessous |
| `manage_files` et `send_file` | par SNI Wi-Fi |
| [Tracker ALttPR Muffins](https://alttprtracker.mfns.dev/) (web, dans Chrome) | directement au Link |

#### Réglages d'EmoTracker

Lancez d'abord `sni.exe`, puis dans le menu de suivi automatique d'EmoTracker, choisissez :

| Réglage | Valeur |
| --- | --- |
| Provider | **SNI** |
| Device | **FX Pak Pro Wi-Fi** (`sd2snes.local:23074`) ; utilisez **Refresh** s'il n'apparaît pas |
| Address Space | **SnesABus** |
| Memory Mapping | **Auto** |

Cliquez ensuite sur **Start**. **Reset System** et **Reset to Menu** (retour au menu de la sd2snes) fonctionnent à partir du même menu.

### Trackers web

Un tracker qui permet de choisir l'hôte peut aussi se connecter directement au Link, sans SNI. Une page en
`https://` ne le peut que dans Chrome ou Edge, après avoir autorisé l'accès au réseau local.

## Ce qui fonctionne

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
| Déplacer vers un autre dossier | refusé | **impossible**, voir ci-dessous |

**Déplacer des fichiers :** le Link ne permet pas de déplacer un fichier vers un autre dossier ; glisser un fichier
sur un dossier dans `manage_files` échoue donc. Glissez-le vers votre ordinateur, puis de l'ordinateur dans le
dossier, et supprimez l'ancien.

Matériel utilisé : sd2snes Mk.III, firmware 3.0.1, Link 1.0.0, Windows 11. La lecture des 128 Kio de WRAM a pris
environ 0,5 s. Un fichier de 2 Mio a été envoyé à environ 600 Kio/s puis relu, identique, à environ 550 Kio/s ; la
vitesse dépend de votre Wi-Fi. Vos retours avec d'autres configurations sont bienvenus dans les [issues](../../issues).

## Réglages

Facultatifs. Dans `%LOCALAPPDATA%\sni\config.yaml` :

```yaml
# une adresse IP si votre réseau ne trouve pas sd2snes.local ; plusieurs entrées possibles, séparées par des virgules
fxpaklink_hosts: 192.168.1.50:23074
# désactiver le pilote Wi-Fi
fxpaklink_disable: false
```

Les variables d'environnement `SNI_FXPAKLINK_HOSTS` et `SNI_FXPAKLINK_DISABLE` font la même chose.

## Dépannage

| Problème | À vérifier |
| --- | --- |
| La cartouche n'apparaît pas | Console allumée, Link alimenté et sur le même réseau que le PC |
| Toujours rien | Dans PowerShell : `Test-NetConnection sd2snes.local -Port 23074`. En cas d'échec, mettez dans `fxpaklink_hosts` l'adresse IP affichée dans le menu de la cartouche |
| `sni.exe` dit qu'il ne peut pas démarrer | Un autre SNI est déjà ouvert |
| L'écriture en WRAM échoue | Il faut un jeu en cours sans puce spéciale, ou un jeu DSP |

Les journaux sont dans `%LOCALAPPDATA%\sni`.

## Sécurité

> [!WARNING]
> Le Link n'a **aucun mot de passe**. Tout appareil de votre réseau peut lire et écrire la mémoire de la console
> et la carte SD à travers lui. Utilisez-le seulement sur un réseau de confiance et n'ouvrez jamais ses ports
> vers Internet.

* Sauvegardez votre carte SD, surtout vos parties, avant de vous fier aux transferts.
* Ne transférez pas de fichiers pendant qu'un jeu tourne.
* Le logiciel est fourni tel quel, sans garantie (voir la [licence](LICENSE)).

## Crédits

* [SNI](https://github.com/alttpo/sni) par jsd1982 et les contributeurs d'ALttPO, qui fait tout le vrai travail.
* [Super Nintendo File Manager](https://github.com/zig-for/snfm) par zig-for (MIT), inclus sans modification dans le téléchargement.
* [sd2snes+ et sd2snes+ Link](https://sd2snes.ludufre.com/) par ludufre.
* [sd2snes](https://github.com/mrehkopf/sd2snes) par mrehkopf.

Le pilote Wi-Fi a été écrit avec l'aide de Claude (Anthropic).

## Licence

[MIT](LICENSE), comme SNI.
