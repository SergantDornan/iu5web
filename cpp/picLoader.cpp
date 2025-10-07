#include <iostream>
#include <string>

int main(int argc, char* argv[]){
	if(argc < 2){
		std::cerr << "============== ERROR ==============" << std::endl;
		return 1;
	}
	std::string name(argv[1]);
	std::string cmd = "mc cp ./" + name + " local/factors/Images/" + name;
	int code = system(cmd.c_str());
	if(code == 0) std::cout << "SUCCESS" << std::endl; 
	return 0;
}