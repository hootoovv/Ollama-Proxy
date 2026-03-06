# ollama反向代理，并记录所有ollama的接口调用和参数。

本项目代码通过GLM5生成。下面列出主要提示，其余1-2次编译错误需要修正的提示未列出。

* prompt1: 用go语言实现一个ollama反向代理，并记录所有ollama的接口调用和参数。最好还能提供一个简单的dashboard和log查看功能。
* prompt2: 修改代码，将监听IP，端口和ollama地址设置为命令行可传入的参数，默认127.0.0.1，8080，http://localhost:11434。
* prompt3: 修改代码，将web目录下的html和css文件硬编码到程序中。这样生成的可执行程序在运行时就不再需要依赖任何外部文件了。
* prompt4: 在dashboard页面中添加输入字节数和输出字节数。


Tested on Ubuntu, Windows not working.