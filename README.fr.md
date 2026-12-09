# SNI Wi-Fi : votre FX Pak Pro / SD2SNES sans le câble USB jusqu'au PC

[English](README.md) · **Français**

Ceci est une version dérivée (fork) non officielle de [SNI (Super Nintendo Interface)](https://github.com/alttpo/sni)
qui ajoute une chose : rejoindre une **FX Pak Pro / SD2SNES par votre réseau local**, au moyen d'un
[sd2snes+ Link](https://sd2snes.ludufre.com/link/) sur ESP32-S3.

Les applications qui fonctionnent déjà avec SNI continuent de fonctionner telles quelles.

## Deux façons de brancher

| Connexion | Le chemin |
| --- | --- |
| 📶 **Wi-Fi** (nouveau) | Votre PC avec SNI → votre réseau Wi-Fi → sd2snes+ Link **branché sur la cartouche** |
| 🔌 **Câble USB** (comme avant) | Votre PC avec SNI → câble USB → cartouche |

Un seul des deux à la fois : le Link et le câble utilisent le même port de la cartouche. Avec le câble, la cartouche
apparaît comme « FX Pak Pro USB (COM…) ». Aucun réglage à changer.

> [!NOTE]
> Ce projet n'est ni affilié ni approuvé par les auteurs de SNI ou du sd2snes+ Link.
> Signalez les problèmes du pilote Wi-Fi ici, pas chez eux.

## Ce qu'il faut

| | |
| --- | --- |
| Cartouche | FX Pak Pro ou SD2SNES avec le [firmware sd2snes+](https://github.com/ludufre/sd2snes) 3.0 ou plus récent |
| Lien Wi-Fi | Carte ESP32-S3 N16R8 programmée comme [sd2snes+ Link](https://sd2snes.ludufre.com/link/) |
| Ordinateur | Windows (téléchargement fourni). Autres systèmes : [compiler soi-même](BUILD.md), non testé |

## D'abord : mettre votre Wi-Fi dans le Link (une seule fois)

> [!IMPORTANT]
> SNI ne demande jamais votre Wi-Fi. Le nom du réseau et le mot de passe s'entrent **dans le Link (la carte
> ESP32-S3)**, à partir de la console. Tant que ce n'est pas fait, SNI ne peut pas trouver la cartouche en Wi-Fi.

1. **Programmez la carte** avec son [installateur web](https://sd2snes.ludufre.com/link/install/), dans Chrome, Edge
   ou Opera. Branchez la carte à l'ordinateur par son port **COM** (ou UART).
2. **Branchez-la :**
   - le port **USB** (OTG) de la carte au **port USB de la cartouche** ;
   - le port **COM** (UART) de la carte à un **chargeur USB 5 V** (1 A recommandé).
3. Allumez la console. Au menu sd2snes+, appuyez sur **X**, puis ouvrez **Link** → **Wi-Fi**.
4. Lancez la recherche des réseaux, choisissez le vôtre et tapez le mot de passe avec le clavier à l'écran.
5. Attendez quelques secondes : l'écran affiche le réseau, l'**adresse IP** et le signal.

Bon à savoir :

* L'ESP32-S3 se connecte seulement au Wi-Fi **2,4 GHz**, pas au 5 GHz.
* Votre ordinateur doit être sur le **même réseau de la maison** que le Link. Les réseaux « invité » le bloquent
  souvent.
* Si le Link ne connaît aucun réseau, après environ 30 s il en crée un, nommé `sd2snes-XXXX`. Connectez-y un
  téléphone et ouvrez `http://192.168.4.1` pour configurer votre Wi-Fi.

Les [instructions du Link](https://sd2snes.ludufre.com/link/install/) font foi si quelque chose diffère.

## Démarrage rapide

1. Installez le Link et son Wi-Fi (ci-dessus).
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
