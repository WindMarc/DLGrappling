import m3u8
import requests
import os
import sys
import subprocess
from lxml import html
from urllib.parse import urljoin

def fetch_m3u8_url_and_title(page_url):
    headers = {
        'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36'
    }
    response = requests.get(page_url, headers=headers)
    
    if response.status_code != 200:
        raise Exception(f"Erreur lors du chargement de la page: {response.status_code}")
    
    tree = html.fromstring(response.content)
    with open('contenu_page.html', 'wb') as f:
        f.write(response.content)
    
    video_title_xpath = '//h2[@class="headline font-family-bold mt-2 ng-star-inserted"]'
    video_title = tree.xpath(video_title_xpath)
    video_title = video_title[0].text if video_title else "Titre non trouvé"
    
    truncated_title = video_title.split(' 2026 European Jiu-Jitsu IBJJF Championship')[0]
    
    content_url_key = '"contentUrl":"'
    start_idx = response.text.find(content_url_key) + len(content_url_key)
    end_idx = response.text.find('"', start_idx)
    m3u8_url = response.text[start_idx:end_idx] if start_idx != -1 and end_idx != -1 else None
    
    if not m3u8_url:
        raise Exception("URL de playlist M3U8 introuvable.")
    
    return truncated_title, m3u8_url

def get_playlist_urls(m3u8_url):
    m3u8_obj = m3u8.load(m3u8_url)
    base_url = m3u8_url.rsplit('/', 1)[0] + '/'
    video_url, audio_url = None, None
    
    for playlist in m3u8_obj.playlists:
        if playlist.stream_info.resolution == (1280, 720):
            video_url = urljoin(base_url, playlist.uri)
    
    for media in m3u8_obj.media:
        if media.type == "AUDIO" and media.default:
            audio_url = urljoin(base_url, media.uri)
    
    return video_url, audio_url

def download_and_merge(video_url, audio_url, output_path):
    output_dir = os.path.join(os.path.dirname(__file__), 'downloaded_segments')
    os.makedirs(output_dir, exist_ok=True)

    video_file = os.path.join(output_dir, 'video.ts')
    audio_file = os.path.join(output_dir, 'audio.ts')

    print(f"video_file -  {video_file} - audio_file - {audio_file}")

    ffmpeg_path = os.path.join(os.path.dirname(__file__), 'ffmpeg', 'bin', 'ffmpeg.exe')
    print(f"ffmpeg_path -  {ffmpeg_path}")

    command = [ffmpeg_path, "-i", video_url, "-c", "copy", video_file]

    subprocess.run(command)

    command = [
        ffmpeg_path,
        "-i", audio_url,
        "-c", "copy",
        audio_file
    ]

    subprocess.run(command)

    command = [
        ffmpeg_path,
        "-i", video_file,
        "-i", audio_file,
        "-c:v", "copy",
        "-c:a", "aac",
        output_path
    ]

    subprocess.run(command, check=True)

    print("Vidéo assemblée avec succès !")

    os.remove(video_file)
    os.remove(audio_file)

def process_file_list(file_path):
    with open(file_path, 'r') as f:
        lines = f.readlines()
    current_person = None
    for line in lines:
        line = line.strip()
        if line.startswith('#'):
            current_person = line.lstrip('#').strip()
        elif current_person and line:
            print(f"Traitement de {current_person} - {line}")

            title, m3u8_link = fetch_m3u8_url_and_title(line)
            print(f"title -  {title} - m3u8 link - {m3u8_link}")

            video_url, audio_url = get_playlist_urls(m3u8_link)
            print(f"video url -  {video_url} - audio url - {audio_url}")

            if video_url and audio_url:
                video_dir = os.path.join(os.path.dirname(__file__), 'Videos', current_person)
                print(f"video dir -  {video_dir}")

                os.makedirs(video_dir, exist_ok=True)

                output_video = os.path.join(video_dir, f"{title.replace(' ', '_')}.mp4")
                print(f"video file -  {output_video}")

                download_and_merge(video_url, audio_url, output_video)
            else:
                print(f"Flux vidéo ou audio non trouvés pour {current_person}.")

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python script.py <file_list>")
        sys.exit(1)

    file_list = sys.argv[1]
    process_file_list(file_list)
