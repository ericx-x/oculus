## Basic configuration: file oculus.yaml

Oculus must have some basic fields to start monitoring one or multiple directories.

`to-scan:` specify the directories or file to recursively scanning, this tag expect one or more directories in a list style, for example: 
```yaml
    to-scan: 
      directories: 
        - internal
      files: 
       - Dockerfile 
```
